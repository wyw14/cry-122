package interlock

import (
	"errors"
	"time"

	"potline/internal/model"
)

type CaptureEvidence struct {
	LeaseID   model.Identity `json:"lease_id"`
	Owner     model.Identity `json:"owner"`
	Ready     bool           `json:"ready"`
	Position  float64        `json:"position"`
	Confirmed bool           `json:"confirmed"`
}

type SeatingEvidence struct {
	ProofID     model.Identity `json:"proof_id"`
	ClampTorque float64        `json:"clamp_torque"`
	Durable     bool           `json:"durable"`
	AnodeID     model.Identity `json:"anode_id"`
}

func (m *Manager) EvaluateAnodePermit(operation model.Revision, capture CaptureEvidence) model.Permit {
	reasons := make([]string, 0, 3)
	if capture.Owner != operation.ID {
		reasons = append(reasons, "capture lease owner mismatch")
	}
	if !capture.Ready || !capture.Confirmed {
		reasons = append(reasons, "capture damper is not confirmed")
	}
	if capture.Position < 95 {
		reasons = append(reasons, "capture damper position is below target")
	}
	permit := model.Permit{
		Operation: operation, Allowed: len(reasons) == 0,
		Reasons: reasons, IssuedAt: m.now().UTC(),
	}
	m.mu.Lock()
	m.permits[operation.ID] = permit
	m.mu.Unlock()
	return permit
}

func (m *Manager) ConfirmSeating(operation model.Revision, evidence SeatingEvidence) (model.Permit, error) {
	if evidence.ProofID == "" || evidence.AnodeID == "" {
		return model.Permit{}, errors.New("seating evidence identity is missing")
	}
	reasons := make([]string, 0, 2)
	if !evidence.Durable {
		reasons = append(reasons, "clamp evidence is not durable")
	}
	if evidence.ClampTorque < 80 {
		reasons = append(reasons, "clamp torque is below minimum")
	}
	permit := model.Permit{Operation: operation, Allowed: len(reasons) == 0, Reasons: reasons, IssuedAt: time.Now().UTC()}
	m.mu.Lock()
	m.permits[operation.ID] = permit
	m.mu.Unlock()
	return permit, nil
}

func (m *Manager) Permit(operationID model.Identity) (model.Permit, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	permit, ok := m.permits[operationID]
	return permit, ok
}
