package model

import "time"

type ActionKind string

const (
	ActionBreak  ActionKind = "break"
	ActionDose   ActionKind = "dose"
	ActionRefill ActionKind = "refill"
	ActionMove   ActionKind = "move"
	ActionDamper ActionKind = "damper"
)

type ActionToken struct {
	ID       Identity   `json:"id"`
	Kind     ActionKind `json:"kind"`
	PotID    string     `json:"pot_id"`
	CycleID  Identity   `json:"cycle_id"`
	Hole     int        `json:"hole,omitempty"`
	Sequence int64      `json:"sequence"`
}

type Receipt struct {
	Token      ActionToken `json:"token"`
	Accepted   bool        `json:"accepted"`
	Position   float64     `json:"position,omitempty"`
	Amount     float64     `json:"amount,omitempty"`
	OccurredAt time.Time   `json:"occurred_at"`
}

type Event struct {
	ID         Identity       `json:"id"`
	Kind       string         `json:"kind"`
	Aggregate  string         `json:"aggregate"`
	Revision   Revision       `json:"revision"`
	OccurredAt time.Time      `json:"occurred_at"`
	Data       map[string]any `json:"data,omitempty"`
}

func NewEvent(kind, aggregate string, revision Revision, now time.Time, data map[string]any) Event {
	return Event{
		ID: NewIdentity("event"), Kind: kind, Aggregate: aggregate,
		Revision: revision, OccurredAt: now.UTC(), Data: data,
	}
}

type Permit struct {
	Operation Revision  `json:"operation"`
	Allowed   bool      `json:"allowed"`
	Reasons   []string  `json:"reasons"`
	IssuedAt  time.Time `json:"issued_at"`
}
