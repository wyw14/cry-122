package feed

import (
	"errors"

	"potline/internal/model"
)

type RefillSession struct {
	Device   string            `json:"device"`
	Token    model.ActionToken `json:"token"`
	Resolved bool              `json:"resolved"`
}

func (s *Service) PauseForRefill(potID string) (RefillSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cycle, ok := s.cycles[potID]
	if !ok || cycle.State != CycleDosing {
		return RefillSession{}, errors.New("dose is not active")
	}
	s.sequences[potID]++
	token := model.ActionToken{
		ID: model.NewIdentity("refill"), Kind: model.ActionRefill, PotID: potID,
		CycleID: cycle.Revision.ID, Hole: cycle.Hole, Sequence: s.sequences[potID],
	}
	cycle.State = CyclePaused
	cycle.UpdatedAt = s.now().UTC()
	s.cycles[potID] = cycle
	s.waiters[token.ID] = potID
	return RefillSession{Device: potID, Token: token}, nil
}

func (s *Service) CompleteRefill(session RefillSession, receipt ActionReceipt) (Cycle, error) {
	if receipt.Kind != model.ActionRefill || !receipt.Accepted {
		return Cycle{}, errors.New("refill receipt is incomplete")
	}
	if session.Token.Kind != model.ActionRefill || session.Token.Sequence != receipt.Sequence || session.Device != receipt.Device {
		return Cycle{}, errors.New("refill receipt identity mismatch")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	potID, ok := s.waiters[session.Token.ID]
	if !ok || potID != session.Device {
		return Cycle{}, errors.New("refill session is not pending")
	}
	cycle := s.cycles[potID]
	if cycle.State != CyclePaused || cycle.Revision.ID != session.Token.CycleID {
		return Cycle{}, errors.New("feed cycle no longer owns refill")
	}
	cycle.State = CycleDosing
	cycle.UpdatedAt = s.now().UTC()
	s.cycles[potID] = cycle
	delete(s.waiters, session.Token.ID)
	return cycle, nil
}
