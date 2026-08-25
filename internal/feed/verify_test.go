package feed

import (
	"context"
	"testing"
	"time"

	"potline/internal/breaker"
	"potline/internal/model"
	"potline/internal/pot"
)

func TestLateBreakerAckCannotCompleteNextFeedCycle(t *testing.T) {
	now := time.Now
	pots := pot.NewManager(nil, now)
	hammer := breaker.NewController(nil, now)
	service := NewService(pots, hammer, now)
	first, err := service.Start(context.Background(), "P12", 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := hammer.Expire(first.BreakerToken); err != nil {
		t.Fatal(err)
	}
	second, err := service.Start(context.Background(), "P12", 3)
	if err != nil {
		t.Fatal(err)
	}
	late := model.Receipt{Token: first.BreakerToken, Accepted: true, OccurredAt: now()}
	if _, err := service.HandleBreaker(late); err == nil {
		t.Fatal("late receipt completed the new feed cycle")
	}
	cycles := service.Cycles()
	if len(cycles) != 1 || !cycles[0].Revision.Same(second.Revision) {
		t.Fatalf("active cycle changed after late receipt: %+v", cycles)
	}
	if cycles[0].State != CycleBreaking {
		t.Fatalf("new cycle advanced to %s without its breaker receipt", cycles[0].State)
	}
}
