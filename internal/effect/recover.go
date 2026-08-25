package effect

import (
	"errors"

	"potline/internal/interlock"
	"potline/internal/model"
)

func (s *Service) StartRecovery(potID string, intervention model.Revision, startSequence int64) (Incident, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	incident, ok := s.incidents[potID]
	if !ok || incident.State == IncidentRecovered {
		return Incident{}, errors.New("active effect incident not found")
	}
	if err := intervention.Validate(); err != nil {
		return Incident{}, err
	}
	incident.State = IncidentRecovering
	incident.Intervention = intervention
	incident.StartSequence = startSequence
	incident.UpdatedAt = s.now().UTC()
	s.incidents[potID] = incident
	s.windows.Bind(potID, intervention, startSequence)
	return incident, nil
}

func (s *Service) Retry(potID string, intervention model.Revision, startSequence int64) (Incident, error) {
	s.mu.Lock()
	incident, ok := s.incidents[potID]
	if !ok || incident.State == IncidentRecovered {
		s.mu.Unlock()
		return Incident{}, errors.New("active effect incident not found")
	}
	incident.State = IncidentRecovering
	incident.Intervention = intervention
	incident.StartSequence = startSequence
	incident.UpdatedAt = s.now().UTC()
	s.incidents[potID] = incident
	s.mu.Unlock()
	s.windows.Bind(potID, intervention, startSequence)
	return incident, nil
}

func (s *Service) ConfirmRecovery(potID string, voltageLimit float64) (interlock.RecoveryEvidence, error) {
	s.mu.RLock()
	incident, ok := s.incidents[potID]
	s.mu.RUnlock()
	if !ok || incident.State != IncidentRecovering {
		return interlock.RecoveryEvidence{}, errors.New("incident is not recovering")
	}
	window := s.windows.WindowAfter(potID, incident.Intervention, incident.StartSequence)
	evidence, err := interlock.EvaluateRecovery(incident.Revision, incident.Intervention, window.Samples, voltageLimit)
	if err != nil {
		return evidence, err
	}
	if !interlock.RecoveryAllowed(evidence) {
		return evidence, errors.New("post-intervention voltage window is not stable")
	}
	if _, err := s.pots.SetPhase(potID, model.PotRecovering, incident.Revision.ID); err != nil {
		return evidence, err
	}
	s.mu.Lock()
	incident.State = IncidentRecovered
	incident.UpdatedAt = s.now().UTC()
	s.incidents[potID] = incident
	s.mu.Unlock()
	return evidence, nil
}
