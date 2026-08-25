package api

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"potline/internal/anode"
	"potline/internal/breaker"
	"potline/internal/current"
	"potline/internal/effect"
	"potline/internal/feed"
	"potline/internal/fume"
	"potline/internal/interlock"
	"potline/internal/journal"
	"potline/internal/line"
	"potline/internal/pot"
	"potline/internal/sampler"
)

type Server struct {
	router      *chi.Mux
	store       *journal.Store
	lines       *line.Registry
	lineControl *line.Control
	pots        *pot.Manager
	aggregator  *line.Aggregator
	windows     *sampler.WindowStore
	sampler     *sampler.Ingestor
	breaker     *breaker.Controller
	feed        *feed.Service
	locks       *interlock.Manager
	current     *current.Controller
	fume        *fume.Service
	anodes      *anode.Service
	effects     *effect.Service
	recovery    *journal.RecoveryCoordinator
	startedAt   time.Time
}

func NewServer(dataRoot string) (*Server, error) {
	if dataRoot == "" {
		return nil, errors.New("data root is empty")
	}
	now := time.Now
	store, err := journal.NewStore(filepath.Join(dataRoot, "journal"))
	if err != nil {
		return nil, err
	}
	lines := line.NewRegistry(now())
	lineControl := line.NewControl(lines)
	if _, err := lineControl.BeginRun("L1", now()); err != nil {
		return nil, err
	}
	pots := pot.NewManager(store, now)
	aggregator := line.NewAggregator()
	windows := sampler.NewWindowStore(12)
	ingestor := sampler.NewIngestor(aggregator, pots, windows)
	breakerController := breaker.NewController(store, now)
	locks := interlock.NewManager(now)
	currentController := current.NewController(locks, store, now)
	fumeManager := fume.NewManager(100, now)
	fumeDriver := fume.NewDriver(5*time.Millisecond, now)
	fumeService := fume.NewService(fumeManager, fumeDriver)
	feedService := feed.NewService(pots, breakerController, now)
	anodeService := anode.NewService(pots, locks, fumeService, currentController, store, now)
	effectService := effect.NewService(pots, windows, effect.NewDetector(8), now)
	recovery := journal.NewRecoveryCoordinator(pots, breakerController, feedService)
	server := &Server{
		router: chi.NewRouter(), store: store, lines: lines, lineControl: lineControl,
		pots: pots, aggregator: aggregator, windows: windows, sampler: ingestor,
		breaker: breakerController, feed: feedService, locks: locks, current: currentController,
		fume: fumeService, anodes: anodeService, effects: effectService,
		recovery: recovery, startedAt: now().UTC(),
	}
	server.routes()
	return server, nil
}

func (s *Server) Recover(ctx context.Context) error {
	var currentSnapshot current.Snapshot
	if err := s.store.ReadSnapshot("current", &currentSnapshot); err == nil {
		if err := s.current.Recover(currentSnapshot); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var fumeSnapshot fume.Snapshot
	if err := s.store.ReadSnapshot("fume", &fumeSnapshot); err == nil {
		if err := s.fume.Manager().Recover(fumeSnapshot); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return s.recovery.Recover(ctx)
}

func (s *Server) Handler() http.Handler {
	return s.router
}
