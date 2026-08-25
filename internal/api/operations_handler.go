package api

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"potline/internal/line"
	"potline/internal/model"
	"potline/internal/sampler"
)

func (s *Server) postSampleBatch(writer http.ResponseWriter, request *http.Request) {
	var samples []line.Sample
	if err := decode(request, &samples); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	owned := sampler.CloneBatch(samples)
	results, err := s.sampler.IngestBatch(request.Context(), owned)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{
		"samples": results, "segments": sampler.GroupBySegment(results),
	})
}

func (s *Server) getCurrent(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.current.Snapshot())
}

func (s *Server) postDiversion(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		FaultPot    string             `json:"fault_pot"`
		Adjustments map[string]float64 `json:"adjustments"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	operation, err := s.current.BeginDiversion(payload.FaultPot, payload.Adjustments)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	if err := s.store.SaveSnapshot("current", s.current.Snapshot()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusCreated, operation)
}

func (s *Server) postDiversionFailure(writer http.ResponseWriter, request *http.Request) {
	operationID := model.Identity(chi.URLParam(request, "operationID"))
	if err := s.current.Fail(operationID); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	_ = s.store.SaveSnapshot("current", s.current.Snapshot())
	writeJSON(writer, http.StatusOK, map[string]any{"failed": operationID})
}

func (s *Server) postDiversionRollback(writer http.ResponseWriter, request *http.Request) {
	operationID := model.Identity(chi.URLParam(request, "operationID"))
	operation, err := s.current.Rollback(operationID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	if err := s.store.SaveSnapshot("current", s.current.Snapshot()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, operation)
}

func (s *Server) postDiversionCompletion(writer http.ResponseWriter, request *http.Request) {
	operationID := model.Identity(chi.URLParam(request, "operationID"))
	if err := s.current.Complete(operationID); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	_ = s.store.SaveSnapshot("current", s.current.Snapshot())
	writeJSON(writer, http.StatusOK, map[string]any{"completed": operationID})
}

func (s *Server) getInterlocks(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{
		"jobs": s.locks.Jobs(), "protections": s.locks.Protections(),
	})
}

func (s *Server) getEvents(writer http.ResponseWriter, request *http.Request) {
	aggregates := strings.Split(request.URL.Query().Get("aggregates"), ",")
	filtered := aggregates[:0]
	for _, aggregate := range aggregates {
		if aggregate != "" {
			filtered = append(filtered, aggregate)
		}
	}
	if len(filtered) == 0 {
		writeError(writer, http.StatusBadRequest, errors.New("aggregates query is required"))
		return
	}
	events, err := s.store.AllEvents(filtered)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, events)
}

func (s *Server) getEvidence(writer http.ResponseWriter, request *http.Request) {
	record, payload, err := s.store.Evidence(model.Identity(chi.URLParam(request, "evidenceID")))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"record": record, "payload_base64": base64.StdEncoding.EncodeToString(payload),
	})
}

func (s *Server) getOperationSteps(writer http.ResponseWriter, request *http.Request) {
	steps, err := s.store.OperationSteps(model.Identity(chi.URLParam(request, "operationID")))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"steps": steps, "read_at": time.Now().UTC()})
}

func (s *Server) getReceipts(writer http.ResponseWriter, request *http.Request) {
	receipts, err := s.store.Receipts(chi.URLParam(request, "device"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, receipts)
}
