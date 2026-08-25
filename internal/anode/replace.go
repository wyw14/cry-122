package anode

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/current"
	"potline/internal/fume"
	"potline/internal/interlock"
	"potline/internal/journal"
	"potline/internal/model"
	"potline/internal/pot"
)

type State string

const (
	StatePrepared    State = "prepared"
	StateHoodOpen    State = "hood_open"
	StatePositioning State = "positioning"
	StateSeated      State = "seated"
	StateHoodClosed  State = "hood_closed"
	StateAborted     State = "aborted"
)

type Replacement struct {
	Operation model.Revision   `json:"operation"`
	PotID     string           `json:"pot_id"`
	AnodeID   model.Identity   `json:"anode_id"`
	State     State            `json:"state"`
	Capture   fume.Preparation `json:"capture"`
	ProofID   model.Identity   `json:"proof_id,omitempty"`
	Target    float64          `json:"target"`
	StartedAt time.Time        `json:"started_at"`
	UpdatedAt time.Time        `json:"updated_at"`
	LastError string           `json:"last_error,omitempty"`
}

type operationRuntime struct {
	cancel context.CancelFunc
	done   chan struct{}
}

type Service struct {
	mu        sync.RWMutex
	jobs      map[model.Identity]Replacement
	runtimes  map[model.Identity]operationRuntime
	pots      *pot.Manager
	locks     *interlock.Manager
	capture   *fume.Service
	current   *current.Controller
	store     *journal.Store
	now       func() time.Time
	stepDelay time.Duration
}

func NewService(pots *pot.Manager, locks *interlock.Manager, capture *fume.Service, currentController *current.Controller, store *journal.Store, now func() time.Time) *Service {
	return NewServiceWithDelay(pots, locks, capture, currentController, store, now, 25*time.Millisecond)
}

func NewServiceWithDelay(pots *pot.Manager, locks *interlock.Manager, capture *fume.Service, currentController *current.Controller, store *journal.Store, now func() time.Time, stepDelay time.Duration) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{
		jobs: make(map[model.Identity]Replacement), runtimes: make(map[model.Identity]operationRuntime),
		pots: pots, locks: locks, capture: capture, current: currentController, store: store,
		now: now, stepDelay: stepDelay,
	}
}

func (s *Service) Start(ctx context.Context, potID, branch string, demand int) (Replacement, error) {
	potState, ok := s.pots.State(potID)
	if !ok {
		return Replacement{}, errors.New("pot not found")
	}
	if !potState.CanReplaceAnode() {
		return Replacement{}, errors.New("pot phase blocks anode replacement")
	}
	operation := model.NewRevision("anode-operation", 1, s.now())
	if _, err := s.locks.Prepare(operation, potID); err != nil {
		return Replacement{}, err
	}
	preparation, err := s.capture.Prepare(ctx, operation, potID, branch, demand)
	if err != nil {
		return Replacement{}, err
	}
	permit := s.locks.EvaluateAnodePermit(operation, preparation.Proof)
	if !permit.Allowed {
		_ = s.capture.Release(preparation)
		return Replacement{}, errors.New("capture permit blocked anode replacement")
	}
	if _, err := s.locks.SetJobState(operation, interlock.JobActive, "capture confirmed"); err != nil {
		_ = s.capture.Release(preparation)
		return Replacement{}, err
	}
	replacement := Replacement{
		Operation: operation, PotID: potID, AnodeID: model.NewIdentity("anode"),
		State: StateHoodOpen, Capture: preparation, Target: -12,
		StartedAt: s.now().UTC(), UpdatedAt: s.now().UTC(),
	}
	workerContext, cancel := context.WithCancel(context.Background())
	runtime := operationRuntime{cancel: cancel, done: make(chan struct{})}
	s.mu.Lock()
	s.jobs[operation.ID] = replacement
	s.runtimes[operation.ID] = runtime
	s.mu.Unlock()
	go s.runPositioning(workerContext, replacement, runtime.done)
	return replacement, nil
}

func (s *Service) Jobs() []Replacement {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Replacement, 0, len(s.jobs))
	for _, job := range s.jobs {
		result = append(result, job)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartedAt.Before(result[j].StartedAt) })
	return result
}

func (s *Service) Job(operationID model.Identity) (Replacement, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[operationID]
	return job, ok
}
