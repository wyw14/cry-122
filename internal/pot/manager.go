package pot

import (
	"context"
	"errors"
	"os"
	"sort"
	"sync"
	"time"

	"potline/internal/journal"
	"potline/internal/model"
)

type Manager struct {
	mu     sync.RWMutex
	pots   map[string]model.PotState
	store  *journal.Store
	now    func() time.Time
	loaded bool
}

func NewManager(store *journal.Store, now func() time.Time) *Manager {
	if now == nil {
		now = time.Now
	}
	manager := &Manager{pots: make(map[string]model.PotState), store: store, now: now}
	for _, id := range []string{"P12", "P24", "P31", "P32"} {
		manager.pots[id] = model.NewPot(id, "L1", now())
	}
	return manager
}

func (m *Manager) List() []model.PotState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]model.PotState, 0, len(m.pots))
	for _, state := range m.pots {
		result = append(result, state)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

func (m *Manager) State(id string) (model.PotState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	state, ok := m.pots[id]
	return state, ok
}

func (m *Manager) UpdateSample(id string, voltage, current, temperature float64, now time.Time) (model.PotState, error) {
	m.mu.Lock()
	state, ok := m.pots[id]
	if !ok {
		m.mu.Unlock()
		return model.PotState{}, errors.New("pot not found")
	}
	state.Voltage = voltage
	state.Current = current
	state.Temperature = temperature
	state.UpdatedAt = now.UTC()
	m.pots[id] = state
	m.mu.Unlock()
	if m.store != nil {
		event := model.NewEvent("pot.sample", id, state.Cycle, now, map[string]any{
			"voltage": voltage, "current": current, "temperature": temperature,
		})
		if err := m.store.Append(event); err != nil {
			return model.PotState{}, err
		}
		if err := m.SaveSnapshot(); err != nil {
			return model.PotState{}, err
		}
	}
	return state, nil
}

func (m *Manager) RecoverCycles(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if m.store != nil {
		if err := m.RestoreSnapshot(ctx); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	m.mu.Lock()
	m.loaded = true
	m.mu.Unlock()
	return nil
}

func (m *Manager) CyclesLoaded() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.loaded
}
