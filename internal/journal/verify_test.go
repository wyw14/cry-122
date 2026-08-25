package journal

import (
	"context"
	"reflect"
	"sync"
	"testing"
)

type recoveryTrace struct {
	mu    sync.Mutex
	steps []string
}

func (r *recoveryTrace) add(step string) {
	r.mu.Lock()
	r.steps = append(r.steps, step)
	r.mu.Unlock()
}

type cycleRecovery struct{ trace *recoveryTrace }

func (r cycleRecovery) RecoverCycles(context.Context) error {
	r.trace.add("cycles")
	return nil
}

type fenceRecovery struct{ trace *recoveryTrace }

func (r fenceRecovery) RecoverFences(context.Context) error {
	r.trace.add("fences")
	return nil
}

type schedulerRecovery struct{ trace *recoveryTrace }

func (r schedulerRecovery) RebuildSchedules(context.Context) error {
	r.trace.add("rebuild")
	return nil
}

func (r schedulerRecovery) StartSchedulers(context.Context) error {
	r.trace.add("start")
	return nil
}

func TestRecoveryLoadsPotCycleFenceBeforeFeedScheduler(t *testing.T) {
	trace := &recoveryTrace{}
	coordinator := NewRecoveryCoordinator(cycleRecovery{trace}, fenceRecovery{trace}, schedulerRecovery{trace})
	if err := coordinator.Recover(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []string{"cycles", "fences", "rebuild", "start"}
	if !reflect.DeepEqual(trace.steps, want) {
		t.Fatalf("recovery order = %v, want %v", trace.steps, want)
	}
}
