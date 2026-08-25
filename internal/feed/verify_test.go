package feed

import (
	"context"
	"testing"
	"time"

	"potline/internal/breaker"
	"potline/internal/model"
	"potline/internal/pot"
)

func TestRefillReceiptCannotCompleteSuspendedDose(t *testing.T) {
	now := time.Now
	pots := pot.NewManager(nil, now)
	hammer := breaker.NewController(nil, now)
	service := NewService(pots, hammer, now)
	cycle, err := service.Start(context.Background(), "P12", 2)
	if err != nil {
		t.Fatal(err)
	}
	cycle, err = service.HandleBreaker(model.Receipt{Token: cycle.BreakerToken, Accepted: true, OccurredAt: now()})
	if err != nil {
		t.Fatal(err)
	}
	doseToken := cycle.DoseToken
	refill, err := service.PauseForRefill("P12")
	if err != nil {
		t.Fatal(err)
	}
	cycle, err = service.CompleteRefill(refill, ActionReceipt{Device: "P12", Kind: model.ActionRefill, Sequence: refill.Token.Sequence, Accepted: true})
	if err != nil {
		t.Fatal(err)
	}
	if cycle.State != CycleDosing {
		t.Fatalf("refill advanced dose to %s", cycle.State)
	}
	if cycle.DoseToken.ID != doseToken.ID || cycle.DoseToken.Sequence != doseToken.Sequence {
		t.Fatalf("refill replaced dose identity: before=%+v after=%+v", doseToken, cycle.DoseToken)
	}
	if _, err := service.CompleteDose(ActionReceipt{Device: "P12", Kind: model.ActionRefill, Sequence: refill.Token.Sequence, Accepted: true, Amount: 1.6}); err == nil {
		t.Fatal("refill receipt was accepted as dose completion")
	}
}
