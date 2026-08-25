package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"potline/internal/web"
)

func (s *Server) routes() {
	s.router.Get("/healthz", s.health)
	s.router.Get("/line", page(web.LinePage))
	s.router.Get("/feeding", page(web.FeedingPage))
	s.router.Get("/anodes", page(web.AnodesPage))
	s.router.Get("/effects", page(web.EffectsPage))
	s.router.Route("/api", func(router chi.Router) {
		router.Get("/lines", s.getLines)
		router.Get("/lines/snapshots", s.getLineSnapshots)
		router.Get("/pots", s.getPots)
		router.Post("/samples", s.postSample)
		router.Post("/samples/batch", s.postSampleBatch)
		router.Get("/feed", s.getFeed)
		router.Post("/feed", s.postFeed)
		router.Post("/feed/breaker", s.postBreakerReceipt)
		router.Post("/feed/dose", s.postDoseReceipt)
		router.Post("/feed/refill", s.postRefill)
		router.Put("/feed/refill", s.putRefill)
		router.Post("/feed/breaker/expire", s.postBreakerExpiry)
		router.Get("/anodes", s.getAnodes)
		router.Post("/anodes", s.postAnode)
		router.Delete("/anodes/{operationID}", s.deleteAnode)
		router.Put("/anodes/{operationID}/seat", s.putAnodeSeating)
		router.Post("/anodes/{potID}/safe", s.postSafeAnode)
		router.Get("/effects", s.getEffects)
		router.Post("/effects", s.postEffect)
		router.Post("/effects/{potID}/recovery", s.postEffectRecovery)
		router.Put("/effects/{potID}/recovery", s.putEffectRecovery)
		router.Post("/effects/{potID}/confirm", s.postEffectConfirmation)
		router.Get("/fume", s.getFume)
		router.Get("/current", s.getCurrent)
		router.Post("/current/diversions", s.postDiversion)
		router.Post("/current/diversions/{operationID}/fail", s.postDiversionFailure)
		router.Post("/current/diversions/{operationID}/rollback", s.postDiversionRollback)
		router.Post("/current/diversions/{operationID}/complete", s.postDiversionCompletion)
		router.Get("/interlocks", s.getInterlocks)
		router.Get("/journal/events", s.getEvents)
		router.Get("/journal/evidence/{evidenceID}", s.getEvidence)
		router.Get("/journal/operations/{operationID}", s.getOperationSteps)
		router.Get("/journal/receipts/{device}", s.getReceipts)
	})
}

func page(render func() string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("content-type", "text/html; charset=utf-8")
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte(render()))
	}
}
