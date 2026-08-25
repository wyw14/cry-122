package current

import (
	"errors"

	"potline/internal/model"
)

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
	for potID, before := range operation.Baseline {
		current := c.setpoints[potID]
		restored := current
		restored.Value = before
		restored.Revision = current.Revision.Next("setpoint", c.now())
		restored.Owner = "rollback:" + string(operation.Operation.ID)
		restored.Priority = 1
		restored.UpdatedAt = c.now().UTC()
		c.setpoints[potID] = restored
	}
	operation.State = DiversionRolledBack
	c.operations[operationID] = operation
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
