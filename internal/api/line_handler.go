package api

import (
	"net/http"
	"time"

	"potline/internal/line"
)

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	run, runOK := s.lineControl.CurrentRun("L1")
	activeAnodeJobs := 0
	for _, job := range s.anodes.Jobs() {
		if s.anodes.OperationActive(job.Operation) {
			activeAnodeJobs++
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"status": "ok", "started_at": s.startedAt,
		"uptime_seconds": time.Since(s.startedAt).Seconds(),
		"line_count":     len(s.lines.Lines()), "pot_count": len(s.pots.List()),
		"scheduler_started": s.feed.SchedulerStarted(),
		"recovery_running":  s.recovery.Running(), "journal_root": s.store.Root(),
		"line_run_current": runOK && s.lineControl.Accepts("L1", run), "active_anode_jobs": activeAnodeJobs,
	})
}

func (s *Server) getLineSnapshots(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.aggregator.Snapshots())
}

func (s *Server) getLines(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.lines.Lines())
}

func (s *Server) getPots(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.pots.List())
}

func (s *Server) postSample(writer http.ResponseWriter, request *http.Request) {
	var payload struct {
		PotID       string  `json:"pot_id"`
		Segment     string  `json:"segment"`
		Voltage     float64 `json:"voltage"`
		Current     float64 `json:"current"`
		Temperature float64 `json:"temperature"`
	}
	if err := decode(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	sample, err := s.sampler.Ingest(line.Sample{
		PotID: payload.PotID, Segment: payload.Segment, Voltage: payload.Voltage,
		Current: payload.Current, Temperature: payload.Temperature, CapturedAt: time.Now().UTC(),
	})
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	window, incident, err := s.effects.Observe(request.Context(), sample)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	for _, snapshot := range s.aggregator.Snapshots() {
		if _, err := s.effects.ImportSegmentWindows(snapshot); err != nil {
			writeError(writer, http.StatusConflict, err)
			return
		}
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"sample": sample, "window": window, "incident": incident, "latest": s.windows.Latest(sample.PotID)})
}
