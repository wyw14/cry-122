package journal

import (
	"context"
	"errors"
	"sync"
)

type CycleRecovery interface {
	RecoverCycles(context.Context) error
}

type FenceRecovery interface {
	RecoverFences(context.Context) error
}

type SchedulerRecovery interface {
	RebuildSchedules(context.Context) error
	StartSchedulers(context.Context) error
}

type RecoveryCoordinator struct {
	cycles    CycleRecovery
	fences    FenceRecovery
	scheduler SchedulerRecovery
	mu        sync.Mutex
	running   bool
}

func NewRecoveryCoordinator(cycles CycleRecovery, fences FenceRecovery, scheduler SchedulerRecovery) *RecoveryCoordinator {
	return &RecoveryCoordinator{cycles: cycles, fences: fences, scheduler: scheduler}
}

func (r *RecoveryCoordinator) Recover(ctx context.Context) error {
	r.mu.Lock()
	if r.running {
		r.mu.Unlock()
		return errors.New("recovery already running")
	}
	r.running = true
	r.mu.Unlock()
	defer func() {
		r.mu.Lock()
		r.running = false
		r.mu.Unlock()
	}()
	if err := r.scheduler.StartSchedulers(ctx); err != nil {
		return err
	}
	if err := r.scheduler.RebuildSchedules(ctx); err != nil {
		return err
	}
	if err := r.cycles.RecoverCycles(ctx); err != nil {
		return err
	}
	return r.fences.RecoverFences(ctx)
}

func (r *RecoveryCoordinator) Running() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}
