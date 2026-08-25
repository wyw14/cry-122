package current

import (
	"errors"

	"potline/internal/journal"
	"potline/internal/model"
)

// diversionPriority matches the priority used when a diversion applies its
// deltas (see BeginDiversion). Rollback restores those same steps and must
// honour any higher-priority control that took over a pot after the diversion
// began — for example a protection limit issued while the diversion was in
// flight. Restoring through apply() lets the priority guard skip pots the
// diversion no longer owns instead of clobbering the newer control.
const diversionPriority = 5

func (c *Controller) Rollback(operationID model.Identity) (Diversion, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	operation, ok := c.operations[operationID]
	if !ok {
		return Diversion{}, errors.New("diversion operation not found")
	}
	if operation.State != DiversionApplying && operation.State != DiversionFailed {
		return Diversion{}, errors.New("diversion cannot be rolled back")
	}
	// Compensate only the steps this diversion actually owns. The Baseline
	// snapshot is stale by construction: it was captured before the diversion
	// began and spans pots the diversion never touched, so restoring from it
	// silently discards controls applied afterwards — e.g. protection limits
	// issued after the fault. Deltas record exactly what this operation did
	// and the per-pot value to revert to, which is all a rollback should touch.
	steps := make([]journal.OperationStep, 0, len(operation.Deltas))
	for _, delta := range operation.Deltas {
		_, err := c.apply(delta.PotID, delta.Before, "rollback:"+string(operation.Operation.ID), diversionPriority)
		steps = append(steps, journal.OperationStep{
			Operation: operation.Operation, Resource: delta.PotID,
			Owner: string(operation.Operation.ID), Delta: delta.Applied,
			AppliedAt: delta.AppliedRevision.CreatedAt,
			// Reverted reflects whether this step's compensation succeeded. A
			// higher-priority control (e.g. a protection limit) that took over
			// the pot after the diversion began makes apply() refuse the
			// restore; the step is left in place with Reverted=false so the
			// journal records the partial compensation instead of masking it.
			Reverted: err == nil,
		})
	}
	operation.State = DiversionRolledBack
	c.operations[operationID] = operation
	if c.store != nil && len(steps) > 0 {
		_ = c.store.SaveOperationSteps(operation.Operation, steps)
	}
	return operation, nil
}

func (c *Controller) Fail(operationID model.Identity) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	operation, ok := c.operations[operationID]
	if !ok {
		return errors.New("diversion operation not found")
	}
	operation.State = DiversionFailed
	c.operations[operationID] = operation
	return nil
}
