package line

import (
	"errors"
	"sync"
	"time"

	"potline/internal/model"
)

type Control struct {
	mu          sync.RWMutex
	registry    *Registry
	generations map[string]model.Revision
}

func NewControl(registry *Registry) *Control {
	return &Control{registry: registry, generations: make(map[string]model.Revision)}
}

func (c *Control) BeginRun(lineID string, now time.Time) (model.Revision, error) {
	base, ok := c.registry.Generation(lineID)
	if !ok {
		return model.Revision{}, errors.New("line not found")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	current, exists := c.generations[lineID]
	if !exists {
		current = model.NewRevision("run", base.Generation, now)
	} else {
		current = current.Next("run", now)
	}
	c.generations[lineID] = current
	return current, nil
}

func (c *Control) CurrentRun(lineID string) (model.Revision, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	revision, ok := c.generations[lineID]
	return revision, ok
}

func (c *Control) Accepts(lineID string, revision model.Revision) bool {
	current, ok := c.CurrentRun(lineID)
	return ok && current.Same(revision)
}
