package feed

import (
	"context"
	"errors"

	"potline/internal/model"
)

type EffectDose struct {
	Incident model.Revision    `json:"incident"`
	Token    model.ActionToken `json:"token"`
	Amount   float64           `json:"amount"`
}

func (s *Service) PlanEffectDose(ctx context.Context, potID string, incident model.Revision, amount float64) (EffectDose, error) {
	select {
	case <-ctx.Done():
		return EffectDose{}, ctx.Err()
	default:
	}
	if amount <= 0 {
		return EffectDose{}, errors.New("effect dose amount must be positive")
	}
	if err := incident.Validate(); err != nil {
		return EffectDose{}, err
	}
	s.mu.Lock()
	s.sequences[potID]++
	sequence := s.sequences[potID]
	s.mu.Unlock()
	return EffectDose{
		Incident: incident,
		Token:    model.ActionToken{ID: model.NewIdentity("effect-dose"), Kind: model.ActionDose, PotID: potID, CycleID: incident.ID, Sequence: sequence},
		Amount:   amount,
	}, nil
}
