package anode

import (
	"context"
	"testing"
	"time"

	"potline/internal/current"
	"potline/internal/fume"
	"potline/internal/interlock"
	"potline/internal/journal"
	"potline/internal/pot"
)

func TestAnodeJobCancellationStopsPositioningWorker(t *testing.T) {
	now := time.Now
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pots := pot.NewManager(store, now)
	locks := interlock.NewManager(now)
	currents := current.NewController(locks, store, now)
	capture := fume.NewService(fume.NewManager(100, now), fume.NewDriver(0, now))
	service := NewServiceWithDelay(pots, locks, capture, currents, store, now, 15*time.Millisecond)
	job, err := service.Start(context.Background(), "P12", "north-a", 35)
	if err != nil {
		t.Fatal(err)
	}
	cancelContext, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	result, err := service.Cancel(cancelContext, job.Operation.ID, 18, "manual safe takeover")
	if err != nil {
		t.Fatal(err)
	}
	if result.State != StateAborted {
		t.Fatalf("operation state = %s, want %s", result.State, StateAborted)
	}
	time.Sleep(140 * time.Millisecond)
	state, ok := pots.State("P12")
	if !ok {
		t.Fatal("pot state missing")
	}
	if state.AnodeHeight != 18 {
		t.Fatalf("anode height changed after cancellation: got %.1f want 18.0", state.AnodeHeight)
	}
	if service.OperationActive(job.Operation) {
		t.Fatal("cancelled operation remains active")
	}
}
