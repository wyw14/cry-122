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
	for _, delta := range operation.Deltas {
		current := c.setpoints[delta.PotID]
		protection, protected := c.protections.Protection(delta.PotID)
		if protected && protection.Revision.CreatedAt.After(delta.AppliedRevision.CreatedAt) {
			continue
		}
		if current.Owner != string(operation.Operation.ID) || current.Revision.ID != delta.AppliedRevision.ID {
			continue
		}
		restored := current
		restored.Value = current.Value - delta.Applied
		restored.Revision = current.Revision.Next("setpoint", c.now())
		restored.Owner = "rollback:" + string(operation.Operation.ID)
		restored.Priority = 1
		restored.UpdatedAt = c.now().UTC()
		c.setpoints[delta.PotID] = restored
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
