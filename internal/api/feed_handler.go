package api

import (
	"net/http"
	"time"

	"potline/internal/feed"
	"potline/internal/model"
)

func (s *Server) getFeed(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.feed.Cycles())
}

func (s *Server) postFeed(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		PotID string `json:"pot_id"`
		Hole  int    `json:"hole"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, err := s.feed.Start(request.Context(), payload.PotID, payload.Hole)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, cycle)
}

func (s *Server) postBreakerReceipt(writer http.ResponseWriter, request *http.Request) {
	var receipt model.Receipt
	if err := decode(request, &receipt); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if receipt.OccurredAt.IsZero() {
		receipt.OccurredAt = time.Now().UTC()
	}
	cycle, err := s.feed.HandleBreaker(receipt)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	if _, err := s.store.RecordReceipt(receipt.Token.PotID, receipt.Token.Kind, receipt.Token.Sequence, receipt.Accepted, receipt.OccurredAt); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, cycle)
}

func (s *Server) postDoseReceipt(writer http.ResponseWriter, request *http.Request) {
	var receipt feed.ActionReceipt
	if err := decode(request, &receipt); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, err := s.feed.CompleteDose(receipt)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	if _, err := s.store.RecordReceipt(receipt.Device, receipt.Kind, receipt.Sequence, receipt.Accepted, time.Now()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, cycle)
}

func (s *Server) postRefill(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		PotID string `json:"pot_id"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	session, err := s.feed.PauseForRefill(payload.PotID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, session)
}

func (s *Server) putRefill(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		Session feed.RefillSession `json:"session"`
		Receipt feed.ActionReceipt `json:"receipt"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, err := s.feed.CompleteRefill(payload.Session, payload.Receipt)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	if _, err := s.store.RecordReceipt(payload.Receipt.Device, payload.Receipt.Kind, payload.Receipt.Sequence, payload.Receipt.Accepted, time.Now()); err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, cycle)
}

func (s *Server) postBreakerExpiry(writer http.ResponseWriter, request *http.Request) {
	var token model.ActionToken
	if err := decode(request, &token); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.breaker.Expire(token); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"expired": token.ID})
}
