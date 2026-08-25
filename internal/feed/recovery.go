package feed

import (
	"context"
	"errors"
)

func (s *Service) RebuildSchedules(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if !s.pots.CyclesLoaded() {
		return errors.New("pot cycles are not recovered")
	}
	if !s.breaker.FencesRecovered() {
		return errors.New("breaker fences are not recovered")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for potID, cycle := range s.cycles {
		if !s.pots.CycleMatches(potID, cycle.Revision) {
			delete(s.cycles, potID)
			delete(s.waiters, cycle.BreakerToken.ID)
		}
	}
	return nil
}

func (s *Service) StartSchedulers(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if !s.pots.CyclesLoaded() || !s.breaker.FencesRecovered() {
		return errors.New("feed scheduler fencing is unresolved")
	}
	s.mu.Lock()
	s.started = true
	s.mu.Unlock()
	return nil
}

func (s *Service) SchedulerStarted() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.started
}
