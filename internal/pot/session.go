package pot

import (
	"errors"
	"time"

	"potline/internal/model"
)

func (m *Manager) StartCycle(potID string) (model.Revision, error) {
	m.mu.Lock()
	state, ok := m.pots[potID]
	if !ok {
		m.mu.Unlock()
		return model.Revision{}, errors.New("pot not found")
	}
	if !state.CanFeed() {
		m.mu.Unlock()
		return model.Revision{}, errors.New("pot phase blocks feeding")
	}
	state.Cycle = state.Cycle.Next("cycle", m.now())
	m.pots[potID] = state
	m.mu.Unlock()
	if err := m.Touch(potID, m.now()); err != nil {
		return model.Revision{}, err
	}
	if m.store != nil {
		if err := m.SaveSnapshot(); err != nil {
			return model.Revision{}, err
		}
	}
	return state.Cycle, nil
}

func (m *Manager) Cycle(potID string) (model.Revision, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	state, ok := m.pots[potID]
	if !ok {
		return model.Revision{}, false
	}
	return state.Cycle, true
}

func (m *Manager) CycleMatches(potID string, cycle model.Revision) bool {
	current, ok := m.Cycle(potID)
	return ok && current.Same(cycle)
}

func (m *Manager) Touch(potID string, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, ok := m.pots[potID]
	if !ok {
		return errors.New("pot not found")
	}
	state.UpdatedAt = now.UTC()
	m.pots[potID] = state
	return nil
}
