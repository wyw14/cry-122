package pot

import (
	"context"
	"errors"

	"potline/internal/model"
)

type Snapshot struct {
	Pots []model.PotState `json:"pots"`
}

func (m *Manager) SaveSnapshot() error {
	if m.store == nil {
		return errors.New("pot journal is unavailable")
	}
	return m.store.SaveSnapshot("pots", Snapshot{Pots: m.List()})
}

func (m *Manager) RestoreSnapshot(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if m.store == nil {
		return errors.New("pot journal is unavailable")
	}
	var snapshot Snapshot
	if err := m.store.ReadSnapshot("pots", &snapshot); err != nil {
		return err
	}
	recovered := make(map[string]model.PotState, len(snapshot.Pots))
	for _, state := range snapshot.Pots {
		if err := state.Validate(); err != nil {
			return err
		}
		recovered[state.ID] = state
	}
	m.mu.Lock()
	m.pots = recovered
	m.loaded = true
	m.mu.Unlock()
	return nil
}
