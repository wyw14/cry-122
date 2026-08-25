package anode

import (
	"context"
	"time"

	"potline/internal/interlock"
	"potline/internal/model"
)

func (s *Service) runPositioning(ctx context.Context, replacement Replacement, done chan struct{}) {
	defer close(done)
	targets := []float64{-2, -5, -8, -10, replacement.Target}
	for _, target := range targets {
		timer := time.NewTimer(s.stepDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
		job, ok := s.locks.Job(replacement.Operation.ID)
		if !ok || !job.Operation.Same(replacement.Operation) || job.State != interlock.JobActive {
			return
		}
		if err := s.pots.SetAnodeHeight(replacement.PotID, replacement.Operation, target, s.now()); err != nil {
			s.failPositioning(replacement.Operation.ID, err)
			return
		}
		s.mu.Lock()
		current := s.jobs[replacement.Operation.ID]
		if !current.Operation.Same(replacement.Operation) || current.State == StateAborted {
			s.mu.Unlock()
			return
		}
		current.State = StatePositioning
		current.Target = target
		current.UpdatedAt = s.now().UTC()
		s.jobs[replacement.Operation.ID] = current
		s.mu.Unlock()
	}
}

func (s *Service) failPositioning(operationID model.Identity, err error) {
	s.mu.Lock()
	job, ok := s.jobs[operationID]
	if ok {
		job.LastError = err.Error()
		job.UpdatedAt = s.now().UTC()
		s.jobs[operationID] = job
	}
	s.mu.Unlock()
}

func (s *Service) WaitPositioning(ctx context.Context, operationID model.Identity) error {
	s.mu.RLock()
	runtime, ok := s.runtimes[operationID]
	s.mu.RUnlock()
	if !ok {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-runtime.done:
		return nil
	}
}
