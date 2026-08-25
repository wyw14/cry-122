package fume

import (
	"context"
	"errors"
	"sync"
	"time"
)

type DamperState string

const (
	DamperPending   DamperState = "pending"
	DamperConfirmed DamperState = "confirmed"
	DamperTimedOut  DamperState = "timed_out"
)

type DamperResult struct {
	Branch     string      `json:"branch"`
	State      DamperState `json:"state"`
	Position   float64     `json:"position"`
	ObservedAt time.Time   `json:"observed_at"`
	Detail     string      `json:"detail,omitempty"`
}

type Driver struct {
	mu        sync.RWMutex
	positions map[string]float64
	delay     time.Duration
	now       func() time.Time
}

func NewDriver(delay time.Duration, now func() time.Time) *Driver {
	if now == nil {
		now = time.Now
	}
	return &Driver{positions: make(map[string]float64), delay: delay, now: now}
}

func (d *Driver) Move(ctx context.Context, branch string, target float64) (DamperResult, error) {
	if branch == "" || target < 0 || target > 100 {
		return DamperResult{}, errors.New("damper request is invalid")
	}
	timer := time.NewTimer(d.delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		d.mu.RLock()
		position := d.positions[branch]
		d.mu.RUnlock()
		return DamperResult{Branch: branch, State: DamperTimedOut, Position: position, ObservedAt: d.now().UTC(), Detail: ctx.Err().Error()}, ctx.Err()
	case <-timer.C:
	}
	d.mu.Lock()
	d.positions[branch] = target
	d.mu.Unlock()
	return DamperResult{Branch: branch, State: DamperConfirmed, Position: target, ObservedAt: d.now().UTC()}, nil
}

func (d *Driver) Position(branch string) float64 {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.positions[branch]
}
