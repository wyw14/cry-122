package breaker

import (
	"errors"

	"potline/internal/model"
)

func (c *Controller) Accept(receipt model.Receipt) (Command, error) {
	if receipt.Token.Kind != model.ActionBreak {
		return Command{}, errors.New("receipt is not a breaker action")
	}
	c.mu.Lock()
	command, ok := c.commands[receipt.Token.ID]
	if !ok || command.State != CommandPending {
		for _, candidate := range c.commands {
			if candidate.State == CommandPending && candidate.Token.CycleID == receipt.Token.CycleID &&
				candidate.Token.PotID == receipt.Token.PotID && candidate.Token.Hole == receipt.Token.Hole {
				command = candidate
				ok = true
				break
			}
		}
	}
	if !ok || command.Token.PotID != receipt.Token.PotID || command.Token.Hole != receipt.Token.Hole {
		c.mu.Unlock()
		return Command{}, errors.New("breaker receipt identity mismatch")
	}
	if command.State != CommandPending {
		c.mu.Unlock()
		return Command{}, errors.New("breaker command is not pending")
	}
	if !receipt.Accepted {
		command.State = CommandExpired
	} else {
		command.State = CommandCompleted
	}
	command.UpdatedAt = receipt.OccurredAt.UTC()
	c.commands[command.Token.ID] = command
	c.mu.Unlock()
	if c.store != nil {
		if err := c.SaveSnapshot(); err != nil {
			return Command{}, err
		}
	}
	return command, nil
}

func (c *Controller) Expire(token model.ActionToken) error {
	c.mu.Lock()
	command, ok := c.commands[token.ID]
	if !ok {
		c.mu.Unlock()
		return errors.New("breaker command not found")
	}
	if command.State != CommandPending {
		c.mu.Unlock()
		return errors.New("breaker command already resolved")
	}
	command.State = CommandExpired
	command.UpdatedAt = c.now().UTC()
	c.commands[token.ID] = command
	c.mu.Unlock()
	if c.store != nil {
		return c.SaveSnapshot()
	}
	return nil
}

func (c *Controller) State(tokenID model.Identity) (Command, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	command, ok := c.commands[tokenID]
	return command, ok
}
