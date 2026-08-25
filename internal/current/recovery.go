package current

import (
	"errors"

	"potline/internal/model"
)

type Snapshot struct {
	Setpoints  []Setpoint  `json:"setpoints"`
	Diversions []Diversion `json:"diversions"`
}

func (c *Controller) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	setpoints := make([]Setpoint, 0, len(c.setpoints))
	for _, value := range c.setpoints {
		setpoints = append(setpoints, value)
	}
	diversions := make([]Diversion, 0, len(c.operations))
	for _, value := range c.operations {
		diversions = append(diversions, value)
	}
	return Snapshot{Setpoints: setpoints, Diversions: diversions}
}

func (c *Controller) Recover(snapshot Snapshot) error {
	setpoints := make(map[string]Setpoint, len(snapshot.Setpoints))
	for _, value := range snapshot.Setpoints {
		if value.PotID == "" || value.Value < 0 {
			return errors.New("invalid current setpoint snapshot")
		}
		setpoints[value.PotID] = value
	}
	operations := make(map[model.Identity]Diversion, len(snapshot.Diversions))
	for _, operation := range snapshot.Diversions {
		if err := operation.Operation.Validate(); err != nil {
			return err
		}
		operations[operation.Operation.ID] = operation
	}
	c.mu.Lock()
	c.setpoints = setpoints
	c.operations = operations
	c.mu.Unlock()
	return nil
}
