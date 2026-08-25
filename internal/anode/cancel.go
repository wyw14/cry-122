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
	// Stop the automatic positioning goroutine before raising the anode to the
	// manual safe height. Otherwise an in-flight seating step can land after
	// the operator's safe position, which is exactly the overrun the abort is
	// meant to prevent. The goroutine is given a bounded window to observe the
	// cancellation; if it cannot stop in time we surface the failure rather
	// than write a safe position over a still-running positioning step.
	if err := s.stopPositioning(ctx, operationID, runtime); err != nil {
		return Replacement{}, err
	}
	select {
	case <-ctx.Done():
		return Replacement{}, ctx.Err()
	default:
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
	s.mu.Unlock()
	return job, nil
}

// stopPositioning halts the automatic positioning goroutine for an operation
// and blocks until it has actually stopped. The positioner is the only writer
// of the automatic seating steps, so waiting here is what guarantees that no
// in-flight step can execute after the operator takes over: by the time the
// caller raises the anode to the manual safe height, the goroutine has exited
// and dropped the positioner target.
func (s *Service) stopPositioning(ctx context.Context, operationID model.Identity, runtime operationRuntime) error {
	runtime.cancel()
	select {
	case <-runtime.done:
	case <-ctx.Done():
		return ctx.Err()
	}
	s.mu.Lock()
	delete(s.runtimes, operationID)
	s.mu.Unlock()
	return nil
}

func (s *Service) OperationActive(operation model.Revision) bool {
	job, ok := s.locks.Job(operation.ID)
	return ok && job.Operation.Same(operation) && job.State == interlock.JobActive
}
