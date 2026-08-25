package fume

import (
	"context"
	"testing"
	"time"

	"potline/internal/interlock"
	"potline/internal/model"
)

func TestFumeDamperTimeoutBlocksAnodePermit(t *testing.T) {
	now := time.Now
	manager := NewManager(100, now)
	driver := NewDriver(50*time.Millisecond, now)
	service := NewService(manager, driver)
	locks := interlock.NewManager(now)
	operation := model.NewRevision("anode-operation", 1, now())
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	preparation, err := service.Prepare(ctx, operation, "P24", "north-a", 40)
	if err != nil {
		if manager.Used() != 0 {
			t.Fatalf("timed out capture retained %d capacity", manager.Used())
		}
		return
	}
	permit := locks.EvaluateAnodePermit(operation, preparation.Proof)
	if permit.Allowed {
		t.Fatalf("damper state %s at %.1f%% produced a ready permit", preparation.Damper.State, preparation.Damper.Position)
	}
}
