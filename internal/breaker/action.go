package breaker

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/journal"
	"potline/internal/model"
)

type CommandState string

const (
	CommandPending   CommandState = "pending"
	CommandCompleted CommandState = "completed"
	CommandExpired   CommandState = "expired"
)

type Command struct {
	Token     model.ActionToken `json:"token"`
	State     CommandState      `json:"state"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type Controller struct {
	mu        sync.RWMutex
	commands  map[model.Identity]Command
	sequence  int64
	store     *journal.Store
	now       func() time.Time
	recovered bool
}

func NewController(store *journal.Store, now func() time.Time) *Controller {
	if now == nil {
		now = time.Now
	}
	return &Controller{commands: make(map[model.Identity]Command), store: store, now: now}
}

func (c *Controller) Issue(ctx context.Context, potID string, hole int, cycle model.Revision) (model.ActionToken, error) {
	select {
	case <-ctx.Done():
		return model.ActionToken{}, ctx.Err()
	default:
	}
	if potID == "" || hole < 1 {
		return model.ActionToken{}, errors.New("breaker pot and hole are required")
	}
	if err := cycle.Validate(); err != nil {
		return model.ActionToken{}, err
	}
	c.mu.Lock()
	c.sequence++
	token := model.ActionToken{
		ID: model.NewIdentity("breaker"), Kind: model.ActionBreak,
		PotID: potID, CycleID: cycle.ID, Hole: hole, Sequence: c.sequence,
	}
	command := Command{Token: token, State: CommandPending, CreatedAt: c.now().UTC(), UpdatedAt: c.now().UTC()}
	c.commands[token.ID] = command
	c.mu.Unlock()
	if c.store != nil {
		event := model.NewEvent("breaker.issued", potID, cycle, c.now(), map[string]any{
			"command_id": token.ID, "hole": hole, "sequence": token.Sequence,
		})
		if err := c.store.Append(event); err != nil {
			return model.ActionToken{}, err
		}
		if err := c.SaveSnapshot(); err != nil {
			return model.ActionToken{}, err
		}
	}
	return token, nil
}

func (c *Controller) Commands() []Command {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]Command, 0, len(c.commands))
	for _, command := range c.commands {
		result = append(result, command)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Token.Sequence < result[j].Token.Sequence })
	return result
}
