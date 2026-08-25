package anode

import (
	"context"
	"errors"
	"time"

	"potline/internal/model"
)

type Intervention struct {
	Revision      model.Revision `json:"revision"`
	PotID         string         `json:"pot_id"`
	StartSequence int64          `json:"start_sequence"`
	TargetHeight  float64        `json:"target_height"`
	AppliedAt     time.Time      `json:"applied_at"`
}

func (s *Service) ApplyEffectMotion(ctx context.Context, potID string, incident model.Revision, startSequence int64, target float64) (Intervention, error) {
	select {
	case <-ctx.Done():
		return Intervention{}, ctx.Err()
	default:
	}
	if err := incident.Validate(); err != nil {
		return Intervention{}, err
	}
	if potID == "" {
		return Intervention{}, errors.New("effect motion pot is empty")
	}
	revision := model.NewRevision("intervention", incident.Generation, s.now())
	if err := s.pots.SetAnodeHeight(potID, revision, target, s.now()); err != nil {
		return Intervention{}, err
	}
	return Intervention{
		Revision: revision, PotID: potID, StartSequence: startSequence,
		TargetHeight: target, AppliedAt: s.now().UTC(),
	}, nil
}

func (s *Service) ApplySafeMotion(potID string, height float64) error {
	return s.pots.SetManualAnodeHeight(potID, height, s.now())
}
