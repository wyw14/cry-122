package pot

import (
	"errors"
	"time"

	"potline/internal/model"
)

func (m *Manager) SetPhase(potID string, phase model.PotPhase, incident model.Identity) (model.PotState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, ok := m.pots[potID]
	if !ok {
		return model.PotState{}, errors.New("pot not found")
	}
	if !transitionAllowed(state.Phase, phase) {
		return model.PotState{}, errors.New("pot phase transition is not allowed")
	}
	state.Phase = phase
	state.ActiveIncident = incident
	state.UpdatedAt = m.now().UTC()
	m.pots[potID] = state
	return state, nil
}

func (m *Manager) SetAnodeHeight(potID string, operation model.Revision, height float64, now time.Time) error {
	if err := operation.Validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	state, ok := m.pots[potID]
	if !ok {
		return errors.New("pot not found")
	}
	if state.Phase == model.PotIsolated {
		return errors.New("isolated pot rejects automatic positioning")
	}
	state.AnodeHeight = height
	state.UpdatedAt = now.UTC()
	m.pots[potID] = state
	return nil
}

func (m *Manager) SetManualAnodeHeight(potID string, height float64, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, ok := m.pots[potID]
	if !ok {
		return errors.New("pot not found")
	}
	state.AnodeHeight = height
	state.UpdatedAt = now.UTC()
	m.pots[potID] = state
	return nil
}

func transitionAllowed(from, to model.PotPhase) bool {
	if from == to {
		return true
	}
	allowed := map[model.PotPhase]map[model.PotPhase]bool{
		model.PotNormal:     {model.PotUnstable: true, model.PotEffect: true, model.PotIsolated: true},
		model.PotUnstable:   {model.PotNormal: true, model.PotEffect: true, model.PotIsolated: true},
		model.PotEffect:     {model.PotRecovering: true, model.PotIsolated: true},
		model.PotRecovering: {model.PotNormal: true, model.PotEffect: true, model.PotIsolated: true},
		model.PotIsolated:   {model.PotRecovering: true},
	}
	return allowed[from][to]
}
