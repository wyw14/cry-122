package effect

import (
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/model"
	"potline/internal/pot"
	"potline/internal/sampler"
)

type IncidentState string

const (
	IncidentActive     IncidentState = "active"
	IncidentRecovering IncidentState = "recovering"
	IncidentRecovered  IncidentState = "recovered"
)

type Incident struct {
	Revision      model.Revision `json:"revision"`
	PotID         string         `json:"pot_id"`
	State         IncidentState  `json:"state"`
	Intervention  model.Revision `json:"intervention"`
	StartSequence int64          `json:"start_sequence"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type Service struct {
	mu        sync.RWMutex
	incidents map[string]Incident
	pots      *pot.Manager
	windows   *sampler.WindowStore
	detector  *Detector
	now       func() time.Time
}

func NewService(pots *pot.Manager, windows *sampler.WindowStore, detector *Detector, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{incidents: make(map[string]Incident), pots: pots, windows: windows, detector: detector, now: now}
}

func (s *Service) Begin(potID string, sequence int64) (Incident, error) {
	if _, ok := s.pots.State(potID); !ok {
		return Incident{}, errors.New("pot not found")
	}
	s.mu.Lock()
	previous, exists := s.incidents[potID]
	generation := int64(1)
	if exists {
		generation = previous.Revision.Generation + 1
	}
	incident := Incident{
		Revision: model.NewRevision("effect", generation, s.now()), PotID: potID,
		State: IncidentActive, StartSequence: sequence, CreatedAt: s.now().UTC(), UpdatedAt: s.now().UTC(),
	}
	s.incidents[potID] = incident
	s.mu.Unlock()
	if _, err := s.pots.SetPhase(potID, model.PotEffect, incident.Revision.ID); err != nil {
		return Incident{}, err
	}
	return incident, nil
}

func (s *Service) Incidents() []Incident {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Incident, 0, len(s.incidents))
	for _, incident := range s.incidents {
		result = append(result, incident)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].PotID < result[j].PotID })
	return result
}

func (s *Service) Detector() *Detector {
	return s.detector
}
