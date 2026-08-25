package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"potline/internal/anode"
	"potline/internal/model"
)

func (s *Server) getAnodes(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.anodes.Jobs())
}

func (s *Server) postAnode(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		PotID  string `json:"pot_id"`
		Branch string `json:"branch"`
		Demand int    `json:"demand"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	job, err := s.anodes.Start(request.Context(), payload.PotID, payload.Branch, payload.Demand)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	_ = s.store.SaveSnapshot("fume", s.fume.Manager().Snapshot())
	writeJSON(writer, http.StatusCreated, job)
}

func (s *Server) deleteAnode(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		SafeHeight float64 `json:"safe_height"`
		Reason     string  `json:"reason"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	job, err := s.anodes.Cancel(request.Context(), model.Identity(chi.URLParam(request, "operationID")), payload.SafeHeight, payload.Reason)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	_ = s.store.SaveSnapshot("fume", s.fume.Manager().Snapshot())
	writeJSON(writer, http.StatusOK, job)
}

func (s *Server) putAnodeSeating(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		Torque float64 `json:"torque"`
		Curve  []byte  `json:"curve"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	waitContext, cancel := context.WithTimeout(request.Context(), 2*time.Second)
	defer cancel()
	operationID := model.Identity(chi.URLParam(request, "operationID"))
	if err := s.anodes.WaitPositioning(waitContext, operationID); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	job, err := s.anodes.Seat(request.Context(), anode.SeatingRequest{
		OperationID: operationID, Torque: payload.Torque, Curve: payload.Curve,
	})
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	_ = s.store.SaveSnapshot("fume", s.fume.Manager().Snapshot())
	_ = s.store.SaveSnapshot("current", s.current.Snapshot())
	writeJSON(writer, http.StatusOK, job)
}

func (s *Server) postSafeAnode(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		Height float64 `json:"height"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	potID := chi.URLParam(request, "potID")
	if err := s.anodes.ApplySafeMotion(potID, payload.Height); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"pot_id": potID, "height": payload.Height})
}
