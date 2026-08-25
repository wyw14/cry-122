package model

import (
	"fmt"
	"time"
)

type PotPhase string

const (
	PotNormal     PotPhase = "normal"
	PotUnstable   PotPhase = "unstable"
	PotEffect     PotPhase = "effect"
	PotRecovering PotPhase = "recovering"
	PotIsolated   PotPhase = "isolated"
)

type PotState struct {
	ID             string    `json:"id"`
	LineID         string    `json:"line_id"`
	Phase          PotPhase  `json:"phase"`
	Cycle          Revision  `json:"cycle"`
	Voltage        float64   `json:"voltage"`
	Current        float64   `json:"current"`
	Temperature    float64   `json:"temperature"`
	AnodeHeight    float64   `json:"anode_height"`
	UpdatedAt      time.Time `json:"updated_at"`
	ActiveIncident Identity  `json:"active_incident,omitempty"`
}

func NewPot(id, lineID string, now time.Time) PotState {
	return PotState{
		ID: id, LineID: lineID, Phase: PotNormal,
		Cycle: NewRevision("cycle", 1, now), Voltage: 4.2,
		Current: 320, Temperature: 955, AnodeHeight: 0,
		UpdatedAt: now.UTC(),
	}
}

func (p PotState) Validate() error {
	if p.ID == "" || p.LineID == "" {
		return fmt.Errorf("pot identity and line are required")
	}
	if err := p.Cycle.Validate(); err != nil {
		return err
	}
	switch p.Phase {
	case PotNormal, PotUnstable, PotEffect, PotRecovering, PotIsolated:
	default:
		return fmt.Errorf("unsupported pot phase %q", p.Phase)
	}
	return nil
}

func (p PotState) CanFeed() bool {
	return p.Phase == PotNormal || p.Phase == PotRecovering
}

func (p PotState) CanReplaceAnode() bool {
	return p.Phase == PotNormal || p.Phase == PotUnstable
}
