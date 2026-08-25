package feed

import (
	"errors"

	"potline/internal/breaker"
	"potline/internal/model"
)

type ActionReceipt struct {
	Device   string           `json:"device"`
	Kind     model.ActionKind `json:"kind"`
	Sequence int64            `json:"sequence"`
	Accepted bool             `json:"accepted"`
	Amount   float64          `json:"amount"`
}

func (s *Service) HandleBreaker(receipt model.Receipt) (Cycle, error) {
	command, err := s.breaker.Accept(receipt)
	if err != nil {
		return Cycle{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	potID, ok := s.waiters[command.Token.ID]
	if !ok {
		return Cycle{}, errors.New("feed cycle is not waiting for breaker command")
	}
	cycle := s.cycles[potID]
	if !cycle.Revision.Same(model.Revision{ID: command.Token.CycleID, Generation: cycle.Revision.Generation, CreatedAt: cycle.Revision.CreatedAt}) ||
		cycle.BreakerToken.ID != command.Token.ID ||
		cycle.BreakerToken.Sequence != command.Token.Sequence {
		return Cycle{}, errors.New("breaker feedback belongs to another feed cycle")
	}
	if command.State != breaker.CommandCompleted {
		return Cycle{}, errors.New("breaker command did not complete")
	}
	s.sequences[potID]++
	cycle.DoseToken = model.ActionToken{
		ID: model.NewIdentity("dose"), Kind: model.ActionDose, PotID: potID,
		CycleID: cycle.Revision.ID, Hole: cycle.Hole, Sequence: s.sequences[potID],
	}
	cycle.State = CycleDosing
	cycle.UpdatedAt = s.now().UTC()
	s.cycles[potID] = cycle
	delete(s.waiters, command.Token.ID)
	return cycle, nil
}

func (s *Service) CompleteDose(receipt ActionReceipt) (Cycle, error) {
	if receipt.Kind != model.ActionDose || !receipt.Accepted || receipt.Amount <= 0 {
		return Cycle{}, errors.New("dose receipt is incomplete")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cycle, ok := s.cycles[receipt.Device]
	if !ok {
		return Cycle{}, errors.New("feed cycle not found")
	}
	if cycle.State != CycleDosing || cycle.DoseToken.Sequence != receipt.Sequence {
		return Cycle{}, errors.New("dose receipt identity mismatch")
	}
	cycle.State = CycleComplete
	cycle.UpdatedAt = s.now().UTC()
	s.cycles[receipt.Device] = cycle
	return cycle, nil
}
