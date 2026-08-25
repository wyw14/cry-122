package current

import (
	"errors"

	"potline/internal/interlock"
	"potline/internal/model"
)

func (c *Controller) ApplyProtection(protection interlock.Protection) (Setpoint, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.apply(protection.PotID, protection.Setpoint, string(protection.Revision.ID), 100+protection.Priority)
}

func (c *Controller) RestoreAfterSeating(potID string, operation model.Revision, permit model.Permit) (Setpoint, error) {
	if !permit.Allowed || !permit.Operation.Same(operation) {
		return Setpoint{}, errors.New("seating permit does not allow current restoration")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.setpoints[potID]
	if !ok {
		return Setpoint{}, errors.New("pot setpoint not found")
	}
	return c.apply(potID, current.Value, string(operation.ID), 10)
}

func (c *Controller) Complete(operationID model.Identity) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	operation, ok := c.operations[operationID]
	if !ok {
		return errors.New("diversion operation not found")
	}
	operation.State = DiversionCompleted
	c.operations[operationID] = operation
	return nil
}
