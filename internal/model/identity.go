package model

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Identity string

type Revision struct {
	ID         Identity  `json:"id"`
	Generation int64     `json:"generation"`
	CreatedAt  time.Time `json:"created_at"`
}

func NewIdentity(prefix string) Identity {
	return Identity(prefix + "-" + uuid.NewString())
}

func NewRevision(prefix string, generation int64, now time.Time) Revision {
	return Revision{ID: NewIdentity(prefix), Generation: generation, CreatedAt: now.UTC()}
}

func (r Revision) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("revision identity is empty")
	}
	if r.Generation < 1 {
		return fmt.Errorf("revision generation must be positive")
	}
	if r.CreatedAt.IsZero() {
		return fmt.Errorf("revision creation time is empty")
	}
	return nil
}

func (r Revision) Same(other Revision) bool {
	return r.ID == other.ID && r.Generation == other.Generation
}

func (r Revision) Next(prefix string, now time.Time) Revision {
	return NewRevision(prefix, r.Generation+1, now)
}
