package fume

import (
	"errors"
	"sync"

	"potline/internal/model"
)

type Snapshot struct {
	Capacity int     `json:"capacity"`
	Used     int     `json:"used"`
	Fence    int64   `json:"fence"`
	Leases   []Lease `json:"leases"`
}

func (m *Manager) Snapshot() Snapshot {
	leasing := m.Leases()
	m.mu.RLock()
	snapshot := Snapshot{Capacity: m.capacity, Used: m.used, Fence: m.fence, Leases: leasing}
	m.mu.RUnlock()
	return snapshot
}

func (m *Manager) Recover(snapshot Snapshot) error {
	if snapshot.Capacity < 1 || snapshot.Used < 0 || snapshot.Used > snapshot.Capacity {
		return errors.New("invalid fume snapshot capacity")
	}
	leasing := make(map[model.Identity]Lease, len(snapshot.Leases))
	used := 0
	for _, lease := range snapshot.Leases {
		if lease.ID == "" || lease.Owner == "" || lease.Demand < 1 {
			return errors.New("invalid fume lease snapshot")
		}
		leasing[lease.ID] = lease
		if lease.Active {
			used += lease.Demand
		}
	}
	if used != snapshot.Used {
		return errors.New("fume snapshot usage mismatch")
	}
	m.mu.Lock()
	m.capacity = snapshot.Capacity
	m.used = used
	m.fence = snapshot.Fence
	m.leases = leasing
	m.mu.Unlock()
	return nil
}

var _ sync.Locker = (*sync.Mutex)(nil)
