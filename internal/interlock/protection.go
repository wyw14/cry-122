package interlock

import (
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/model"
)

type Protection struct {
	PotID     string         `json:"pot_id"`
	Setpoint  float64        `json:"setpoint"`
	Priority  int            `json:"priority"`
	Revision  model.Revision `json:"revision"`
	Reason    string         `json:"reason"`
	AppliedAt time.Time      `json:"applied_at"`
}

func (m *Manager) ApplyProtection(potID string, setpoint float64, priority int, reason string) (Protection, error) {
	if potID == "" || setpoint < 0 || priority < 1 || reason == "" {
		return Protection{}, errors.New("protection request is incomplete")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	previous := m.protections[potID]
	generation := previous.Revision.Generation + 1
	protection := Protection{
		PotID: potID, Setpoint: setpoint, Priority: priority,
		Revision: model.NewRevision("protection", generation, m.now()),
		Reason:   reason, AppliedAt: m.now().UTC(),
	}
	if previous.Priority > protection.Priority {
		return previous, errors.New("higher priority protection is already active")
	}
	m.protections[potID] = protection
	return protection, nil
}

func (m *Manager) Protection(potID string) (Protection, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	protection, ok := m.protections[potID]
	return protection, ok
}

func (m *Manager) Protections() []Protection {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]Protection, 0, len(m.protections))
	for _, protection := range m.protections {
		result = append(result, protection)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PotID < result[j].PotID })
	return result
}

type ProtectionProvider interface {
	Protection(string) (Protection, bool)
}

var _ sync.Locker = (*sync.Mutex)(nil)
