package fume

import (
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/model"
)

type Lease struct {
	ID        model.Identity `json:"id"`
	Owner     model.Identity `json:"owner"`
	PotID     string         `json:"pot_id"`
	Demand    int            `json:"demand"`
	Fence     int64          `json:"fence"`
	Active    bool           `json:"active"`
	CreatedAt time.Time      `json:"created_at"`
}

type Manager struct {
	mu       sync.RWMutex
	capacity int
	used     int
	fence    int64
	leases   map[model.Identity]Lease
	now      func() time.Time
}

func NewManager(capacity int, now func() time.Time) *Manager {
	if capacity < 1 {
		capacity = 100
	}
	if now == nil {
		now = time.Now
	}
	return &Manager{capacity: capacity, leases: make(map[model.Identity]Lease), now: now}
}

func (m *Manager) Acquire(owner model.Revision, potID string, demand int) (Lease, error) {
	if err := owner.Validate(); err != nil {
		return Lease{}, err
	}
	if potID == "" || demand < 1 {
		return Lease{}, errors.New("capture pot and demand are required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.used+demand > m.capacity {
		return Lease{}, errors.New("capture capacity is unavailable")
	}
	m.fence++
	lease := Lease{
		ID: model.NewIdentity("fume"), Owner: owner.ID, PotID: potID,
		Demand: demand, Fence: m.fence, Active: true, CreatedAt: m.now().UTC(),
	}
	m.used += demand
	m.leases[lease.ID] = lease
	return lease, nil
}

func (m *Manager) Release(leaseID model.Identity, owner model.Identity) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	lease, ok := m.leases[leaseID]
	if !ok || !lease.Active {
		return errors.New("capture lease is not active")
	}
	if lease.Owner != owner {
		return errors.New("capture lease owner mismatch")
	}
	lease.Active = false
	m.used -= lease.Demand
	m.leases[leaseID] = lease
	return nil
}

func (m *Manager) Remaining() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.capacity - m.used
}

func (m *Manager) Used() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.used
}

func (m *Manager) Leases() []Lease {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]Lease, 0, len(m.leases))
	for _, lease := range m.leases {
		result = append(result, lease)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Fence < result[j].Fence })
	return result
}
