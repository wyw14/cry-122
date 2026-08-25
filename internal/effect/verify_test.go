package effect

import (
	"testing"
	"time"

	"potline/internal/line"
	"potline/internal/model"
	"potline/internal/pot"
	"potline/internal/sampler"
)

func TestEffectRecoveryRequiresPostInterventionVoltageWindow(t *testing.T) {
	now := time.Now
	pots := pot.NewManager(nil, now)
	windows := sampler.NewWindowStore(12)
	service := NewService(pots, windows, NewDetector(8), now)
	for sequence := int64(1); sequence <= 3; sequence++ {
		windows.Add(line.Sample{PotID: "P31", Segment: "north", Sequence: sequence, Voltage: 4.2, Current: 320, Temperature: 955, CapturedAt: now()})
	}
	incident, err := service.Begin("P31", 3)
	if err != nil {
		t.Fatal(err)
	}
	first := model.NewRevision("intervention", incident.Revision.Generation, now())
	if _, err := service.StartRecovery("P31", first, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ConfirmRecovery("P31", 6); err == nil {
		t.Fatal("first attempt recovered without new samples")
	}
	retry := model.NewRevision("intervention", incident.Revision.Generation+1, now())
	if _, err := service.Retry("P31", retry, 3); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ConfirmRecovery("P31", 6); err == nil {
		t.Fatal("retry reused pre-intervention voltage samples")
	}
	state, _ := pots.State("P31")
	if state.Phase != model.PotEffect {
		t.Fatalf("pot phase advanced to %s without post-intervention evidence", state.Phase)
	}
}
