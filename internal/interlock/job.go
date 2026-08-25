package interlock

import (
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/model"
)

type JobState string

const (
	JobPrepared  JobState = "prepared"
	JobActive    JobState = "active"
	JobAborting  JobState = "aborting"
	JobAborted   JobState = "aborted"
	JobCompleted JobState = "completed"
)

type Job struct {
	Operation model.Revision `json:"operation"`
	PotID     string         `json:"pot_id"`
	State     JobState       `json:"state"`
	Reason    string         `json:"reason,omitempty"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Manager struct {
	mu          sync.RWMutex
	jobs        map[model.Identity]Job
	protections map[string]Protection
	permits     map[model.Identity]model.Permit
	now         func() time.Time
}

func NewManager(now func() time.Time) *Manager {
	if now == nil {
		now = time.Now
	}
	return &Manager{
		jobs: make(map[model.Identity]Job), protections: make(map[string]Protection),
		permits: make(map[model.Identity]model.Permit), now: now,
	}
}

func (m *Manager) Prepare(operation model.Revision, potID string) (Job, error) {
	if err := operation.Validate(); err != nil {
		return Job{}, err
	}
	if potID == "" {
		return Job{}, errors.New("job pot is empty")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.jobs[operation.ID]; exists {
		return Job{}, errors.New("job operation already exists")
	}
	job := Job{Operation: operation, PotID: potID, State: JobPrepared, UpdatedAt: m.now().UTC()}
	m.jobs[operation.ID] = job
	return job, nil
}

func (m *Manager) SetJobState(operation model.Revision, state JobState, reason string) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	job, ok := m.jobs[operation.ID]
	if !ok || !job.Operation.Same(operation) {
		return Job{}, errors.New("job operation not found")
	}
	if !jobTransitionAllowed(job.State, state) {
		return Job{}, errors.New("job state transition is not allowed")
	}
	job.State = state
	job.Reason = reason
	job.UpdatedAt = m.now().UTC()
	m.jobs[operation.ID] = job
	return job, nil
}

func (m *Manager) Job(operationID model.Identity) (Job, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, ok := m.jobs[operationID]
	return job, ok
}

func (m *Manager) Jobs() []Job {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]Job, 0, len(m.jobs))
	for _, job := range m.jobs {
		result = append(result, job)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].UpdatedAt.Before(result[j].UpdatedAt) })
	return result
}

func jobTransitionAllowed(from, to JobState) bool {
	if from == to {
		return true
	}
	allowed := map[JobState]map[JobState]bool{
		JobPrepared: {JobActive: true, JobAborting: true},
		JobActive:   {JobCompleted: true, JobAborting: true},
		JobAborting: {JobAborted: true},
	}
	return allowed[from][to]
}
