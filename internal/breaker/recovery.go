package breaker

import (
	"context"
	"errors"
	"os"

	"potline/internal/model"
)

type Snapshot struct {
	Commands []Command `json:"commands"`
	Sequence int64     `json:"sequence"`
}

func (c *Controller) SaveSnapshot() error {
	if c.store == nil {
		return errors.New("breaker journal is unavailable")
	}
	snapshot := Snapshot{Commands: c.Commands()}
	c.mu.RLock()
	snapshot.Sequence = c.sequence
	c.mu.RUnlock()
	return c.store.SaveSnapshot("breaker", snapshot)
}

func (c *Controller) RecoverFences(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	if c.store != nil {
		var snapshot Snapshot
		if err := c.store.ReadSnapshot("breaker", &snapshot); err == nil {
			if err := c.ReplaceSnapshot(snapshot); err != nil {
				return err
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	c.mu.Lock()
	c.recovered = true
	c.mu.Unlock()
	return nil
}

func (c *Controller) FencesRecovered() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.recovered
}

func (c *Controller) ReplaceSnapshot(snapshot Snapshot) error {
	commands := make(map[model.Identity]Command, len(snapshot.Commands))
	for _, command := range snapshot.Commands {
		if command.Token.ID == "" || command.Token.Kind != model.ActionBreak {
			return errors.New("invalid breaker snapshot")
		}
		commands[command.Token.ID] = command
	}
	c.mu.Lock()
	c.commands = commands
	c.sequence = snapshot.Sequence
	c.recovered = true
	c.mu.Unlock()
	return nil
}
