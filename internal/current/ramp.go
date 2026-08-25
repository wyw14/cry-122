package current

import (
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/interlock"
	"potline/internal/journal"
	"potline/internal/model"
)

type Setpoint struct {
	PotID     string         `json:"pot_id"`
	Value     float64        `json:"value"`
	Revision  model.Revision `json:"revision"`
	Owner     string         `json:"owner"`
	Priority  int            `json:"priority"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type Controller struct {
	mu          sync.RWMutex
	setpoints   map[string]Setpoint
	operations  map[model.Identity]Diversion
	protections interlock.ProtectionProvider
	store       *journal.Store
	now         func() time.Time
}

func NewController(protections interlock.ProtectionProvider, store *journal.Store, now func() time.Time) *Controller {
	if now == nil {
		now = time.Now
	}
	c := &Controller{
		setpoints: make(map[string]Setpoint), operations: make(map[model.Identity]Diversion),
		protections: protections, store: store, now: now,
	}
	for _, potID := range []string{"P12", "P24", "P31", "P32"} {
		c.setpoints[potID] = Setpoint{PotID: potID, Value: 320, Revision: model.NewRevision("setpoint", 1, now()), Owner: "baseline", Priority: 1, UpdatedAt: now().UTC()}
	}
	return c
}

func (c *Controller) Setpoints() []Setpoint {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]Setpoint, 0, len(c.setpoints))
	for _, value := range c.setpoints {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PotID < result[j].PotID })
	return result
}

func (c *Controller) Setpoint(potID string) (Setpoint, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.setpoints[potID]
	return value, ok
}

func (c *Controller) apply(potID string, value float64, owner string, priority int) (Setpoint, error) {
	current, ok := c.setpoints[potID]
	if !ok {
		return Setpoint{}, errors.New("pot setpoint not found")
	}
	if value < 0 {
		return Setpoint{}, errors.New("setpoint cannot be negative")
	}
	if current.Priority > priority {
		return current, errors.New("higher priority setpoint is active")
	}
	result := Setpoint{
		PotID: potID, Value: value,
		Revision: current.Revision.Next("setpoint", c.now()),
		Owner:    owner, Priority: priority, UpdatedAt: c.now().UTC(),
	}
	c.setpoints[potID] = result
	return result, nil
}
