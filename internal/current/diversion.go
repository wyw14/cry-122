package current

import (
	"errors"
	"time"

	"potline/internal/journal"
	"potline/internal/model"
)

type DiversionState string

const (
	DiversionApplying   DiversionState = "applying"
	DiversionFailed     DiversionState = "failed"
	DiversionRolledBack DiversionState = "rolled_back"
	DiversionCompleted  DiversionState = "completed"
)

type Delta struct {
	PotID           string         `json:"pot_id"`
	Before          float64        `json:"before"`
	Applied         float64        `json:"applied"`
	BeforeRevision  model.Revision `json:"before_revision"`
	AppliedRevision model.Revision `json:"applied_revision"`
}

type Diversion struct {
	Operation model.Revision     `json:"operation"`
	FaultPot  string             `json:"fault_pot"`
	Deltas    []Delta            `json:"deltas"`
	Baseline  map[string]float64 `json:"baseline"`
	State     DiversionState     `json:"state"`
	StartedAt time.Time          `json:"started_at"`
}

func (c *Controller) BeginDiversion(faultPot string, adjustments map[string]float64) (Diversion, error) {
	if faultPot == "" || len(adjustments) == 0 {
		return Diversion{}, errors.New("diversion request is incomplete")
	}
	operation := model.NewRevision("diversion", 1, c.now())
	c.mu.Lock()
	baseline := make(map[string]float64, len(c.setpoints))
	for potID, setpoint := range c.setpoints {
		baseline[potID] = setpoint.Value
	}
	deltas := make([]Delta, 0, len(adjustments))
	steps := make([]journal.OperationStep, 0, len(adjustments))
	for potID, delta := range adjustments {
		before, ok := c.setpoints[potID]
		if !ok {
			c.mu.Unlock()
			return Diversion{}, errors.New("diversion references unknown pot")
		}
		after, err := c.apply(potID, before.Value+delta, string(operation.ID), 5)
		if err != nil {
			c.mu.Unlock()
			return Diversion{}, err
		}
		deltas = append(deltas, Delta{PotID: potID, Before: before.Value, Applied: delta, BeforeRevision: before.Revision, AppliedRevision: after.Revision})
		steps = append(steps, journal.OperationStep{Operation: operation, Resource: potID, Owner: string(operation.ID), Delta: delta, AppliedAt: c.now().UTC()})
	}
	diversion := Diversion{Operation: operation, FaultPot: faultPot, Deltas: deltas, Baseline: baseline, State: DiversionApplying, StartedAt: c.now().UTC()}
	c.operations[operation.ID] = diversion
	c.mu.Unlock()
	if c.store != nil {
		if err := c.store.SaveOperationSteps(operation, steps); err != nil {
			return Diversion{}, err
		}
	}
	return diversion, nil
}

func (c *Controller) Diversion(operationID model.Identity) (Diversion, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	operation, ok := c.operations[operationID]
	return operation, ok
}
