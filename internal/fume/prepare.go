package fume

import (
	"context"
	"errors"

	"potline/internal/interlock"
	"potline/internal/model"
)

type Preparation struct {
	Lease  Lease                     `json:"lease"`
	Damper DamperResult              `json:"damper"`
	Proof  interlock.CaptureEvidence `json:"proof"`
}

type Service struct {
	manager *Manager
	driver  *Driver
}

func NewService(manager *Manager, driver *Driver) *Service {
	return &Service{manager: manager, driver: driver}
}

func (s *Service) Prepare(ctx context.Context, operation model.Revision, potID, branch string, demand int) (Preparation, error) {
	lease, err := s.manager.Acquire(operation, potID, demand)
	if err != nil {
		return Preparation{}, err
	}
	damper, err := s.driver.Move(ctx, branch, 100)
	if err != nil {
		_ = s.manager.Release(lease.ID, operation.ID)
		return Preparation{Lease: lease, Damper: damper}, err
	}
	if damper.State != DamperConfirmed || damper.Position < 95 {
		_ = s.manager.Release(lease.ID, operation.ID)
		return Preparation{Lease: lease, Damper: damper}, errors.New("capture damper did not confirm target")
	}
	proof := interlock.CaptureEvidence{
		LeaseID: lease.ID, Owner: operation.ID, Ready: true,
		Position: damper.Position, Confirmed: damper.State == DamperConfirmed,
	}
	return Preparation{Lease: lease, Damper: damper, Proof: proof}, nil
}

func (s *Service) Release(preparation Preparation) error {
	return s.manager.Release(preparation.Lease.ID, preparation.Lease.Owner)
}

func (s *Service) Manager() *Manager {
	return s.manager
}
