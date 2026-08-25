package anode

import (
	"context"
	"errors"

	"potline/internal/interlock"
	"potline/internal/model"
)

type SeatingRequest struct {
	OperationID model.Identity `json:"operation_id"`
	Torque      float64        `json:"torque"`
	Curve       []byte         `json:"curve"`
}

func (s *Service) Seat(ctx context.Context, request SeatingRequest) (Replacement, error) {
	select {
	case <-ctx.Done():
		return Replacement{}, ctx.Err()
	default:
	}
	s.mu.RLock()
	job, ok := s.jobs[request.OperationID]
	s.mu.RUnlock()
	if !ok {
		return Replacement{}, errors.New("anode operation not found")
	}
	if job.State != StatePositioning && job.State != StateHoodOpen {
		return Replacement{}, errors.New("anode operation is not ready for seating")
	}
	record, err := s.store.SaveEvidence(job.Operation.ID, job.PotID, "clamp-torque", request.Curve, s.now())
	if err != nil {
		s.failPositioning(job.Operation.ID, err)
		return Replacement{}, err
	}
	permit, err := s.locks.ConfirmSeating(job.Operation, interlock.SeatingEvidence{
		ProofID: record.ID, ClampTorque: request.Torque, Durable: true, AnodeID: job.AnodeID,
	})
	if err != nil {
		return Replacement{}, err
	}
	if !permit.Allowed {
		return Replacement{}, errors.New("clamp evidence did not satisfy seating permit")
	}
	if _, err := s.current.RestoreAfterSeating(job.PotID, job.Operation, permit); err != nil {
		return Replacement{}, err
	}
	if err := s.capture.Release(job.Capture); err != nil {
		return Replacement{}, err
	}
	if _, err := s.locks.SetJobState(job.Operation, interlock.JobCompleted, "durable clamp proof accepted"); err != nil {
		return Replacement{}, err
	}
	s.mu.Lock()
	job.State = StateHoodClosed
	job.ProofID = record.ID
	job.UpdatedAt = s.now().UTC()
	s.jobs[job.Operation.ID] = job
	delete(s.runtimes, job.Operation.ID)
	s.mu.Unlock()
	return job, nil
}
