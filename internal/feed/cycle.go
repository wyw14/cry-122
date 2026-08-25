package feed

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/breaker"
	"potline/internal/model"
)

type PotCycles interface {
	StartCycle(string) (model.Revision, error)
	CycleMatches(string, model.Revision) bool
	CyclesLoaded() bool
}

type Breaker interface {
	Issue(context.Context, string, int, model.Revision) (model.ActionToken, error)
	Accept(model.Receipt) (breaker.Command, error)
	FencesRecovered() bool
}

type CycleState string

const (
	CycleBreaking CycleState = "breaking"
	CycleDosing   CycleState = "dosing"
	CyclePaused   CycleState = "paused"
	CycleComplete CycleState = "complete"
)

type Cycle struct {
	PotID        string            `json:"pot_id"`
	Revision     model.Revision    `json:"revision"`
	Hole         int               `json:"hole"`
	State        CycleState        `json:"state"`
	BreakerToken model.ActionToken `json:"breaker_token"`
	DoseToken    model.ActionToken `json:"dose_token"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type Service struct {
	mu        sync.RWMutex
	cycles    map[string]Cycle
	waiters   map[model.Identity]string
	sequences map[string]int64
	pots      PotCycles
	breaker   Breaker
	now       func() time.Time
	started   bool
}

func NewService(pots PotCycles, breakerController Breaker, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{
		cycles: make(map[string]Cycle), waiters: make(map[model.Identity]string),
		sequences: make(map[string]int64), pots: pots, breaker: breakerController, now: now,
	}
}

func (s *Service) Start(ctx context.Context, potID string, hole int) (Cycle, error) {
	if hole < 1 {
		return Cycle{}, errors.New("feed hole must be positive")
	}
	revision, err := s.pots.StartCycle(potID)
	if err != nil {
		return Cycle{}, err
	}
	token, err := s.breaker.Issue(ctx, potID, hole, revision)
	if err != nil {
		return Cycle{}, err
	}
	cycle := Cycle{PotID: potID, Revision: revision, Hole: hole, State: CycleBreaking, BreakerToken: token, UpdatedAt: s.now().UTC()}
	s.mu.Lock()
	s.cycles[potID] = cycle
	s.waiters[token.ID] = potID
	s.mu.Unlock()
	return cycle, nil
}

func (s *Service) Cycles() []Cycle {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Cycle, 0, len(s.cycles))
	for _, cycle := range s.cycles {
		result = append(result, cycle)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PotID < result[j].PotID })
	return result
}
