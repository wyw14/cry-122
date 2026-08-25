package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"potline/internal/model"
)

func (s *Server) getEffects(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.effects.Incidents())
}

func (s *Server) postEffect(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		PotID    string `json:"pot_id"`
		Sequence int64  `json:"sequence"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	incident, err := s.effects.Begin(payload.PotID, payload.Sequence)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	dose, err := s.feed.PlanEffectDose(request.Context(), payload.PotID, incident.Revision, 2.4)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"incident": incident, "dose": dose})
}

func (s *Server) postEffectRecovery(writer http.ResponseWriter, request *http.Request) {
	potID := chi.URLParam(request, "potID")
	var payload struct {
		Generation    int64 `json:"generation"`
		StartSequence int64 `json:"start_sequence"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	incidentState := s.effects.Incidents()
	var source model.Revision
	for _, candidate := range incidentState {
		if candidate.PotID == potID {
			source = candidate.Revision
			break
		}
	}
	if source.ID == "" {
		writeError(writer, http.StatusNotFound, errors.New("effect incident not found"))
		return
	}
	startSequence := s.sampler.LastSequence(potID)
	if payload.StartSequence > startSequence {
		startSequence = payload.StartSequence
	}
	intervention, err := s.anodes.ApplyEffectMotion(request.Context(), potID, source, startSequence, -4)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	incident, err := s.effects.StartRecovery(potID, intervention.Revision, intervention.StartSequence)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, incident)
}

func (s *Server) putEffectRecovery(writer http.ResponseWriter, request *http.Request) {
	potID := chi.URLParam(request, "potID")
	startSequence := s.sampler.LastSequence(potID)
	intervention := model.NewRevision("intervention", time.Now().UnixNano(), time.Now())
	incident, err := s.effects.Retry(potID, intervention, startSequence)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, incident)
}

func (s *Server) postEffectConfirmation(writer http.ResponseWriter, request *http.Request) {
	evidence, err := s.effects.ConfirmRecovery(chi.URLParam(request, "potID"), 6)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, evidence)
}

func (s *Server) getFume(writer http.ResponseWriter, request *http.Request) {
	manager := s.fume.Manager()
	writeJSON(writer, http.StatusOK, map[string]any{
		"used": manager.Used(), "remaining": manager.Remaining(), "leases": manager.Leases(),
	})
}
