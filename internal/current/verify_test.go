package current

import (
	"testing"
	"time"

	"potline/internal/interlock"
)

func TestDiversionRollbackPreservesNewProtectionSetpoints(t *testing.T) {
	locks := interlock.NewManager(time.Now)
	controller := NewController(locks, nil, time.Now)
	operation, err := controller.BeginDiversion("P24", map[string]float64{"P31": 20, "P32": 15})
	if err != nil {
		t.Fatal(err)
	}
	protection, err := locks.ApplyProtection("P31", 250, 10, "neighbor overheat")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := controller.ApplyProtection(protection); err != nil {
		t.Fatal(err)
	}
	if err := controller.Fail(operation.Operation.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := controller.Rollback(operation.Operation.ID); err != nil {
		t.Fatal(err)
	}
	protected, _ := controller.Setpoint("P31")
	neighbor, _ := controller.Setpoint("P32")
	if protected.Value != 250 {
		t.Fatalf("protection setpoint overwritten: got %.1f want 250", protected.Value)
	}
	if neighbor.Value != 320 {
		t.Fatalf("owned diversion delta not reverted: got %.1f want 320", neighbor.Value)
	}
	if protected.Owner != string(protection.Revision.ID) {
		t.Fatalf("protection owner changed to %q", protected.Owner)
	}
}
