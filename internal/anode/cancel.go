package anode

import (
	"context"
	"errors"

	"potline/internal/interlock"
	"potline/internal/model"
)

func (s *Service) Cancel(ctx context.Context, operationID model.Identity, safeHeight float64, reason string) (Replacement, error) {
	s.mu.Lock()
	job, ok := s.jobs[operationID]
	runtime, runtimeOK := s.runtimes[operationID]
	s.mu.Unlock()
	if !ok || !runtimeOK {
		return Replacement{}, errors.New("anode operation not found")
	}
	if job.State == StateAborted || job.State == StateHoodClosed {
		return Replacement{}, errors.New("anode operation is already terminal")
	}
	if _, err := s.locks.SetJobState(job.Operation, interlock.JobAborting, reason); err != nil {
		return Replacement{}, err
	}
	runtime.cancel()
	select {
	case <-ctx.Done():
		return Replacement{}, ctx.Err()
	case <-runtime.done:
	}
	if err := s.pots.SetManualAnodeHeight(job.PotID, safeHeight, s.now()); err != nil {
		return Replacement{}, err
	}
	if _, err := s.locks.SetJobState(job.Operation, interlock.JobAborted, reason); err != nil {
		return Replacement{}, err
	}
	if err := s.capture.Release(job.Capture); err != nil {
		return Replacement{}, err
	}
	s.mu.Lock()
	job.State = StateAborted
	job.Target = safeHeight
	job.UpdatedAt = s.now().UTC()
	job.LastError = reason
	s.jobs[operationID] = job
	delete(s.runtimes, operationID)
	s.mu.Unlock()
	return job, nil
}

func (s *Service) OperationActive(operation model.Revision) bool {
	job, ok := s.locks.Job(operation.ID)
	return ok && job.Operation.Same(operation) && job.State == interlock.JobActive
}
