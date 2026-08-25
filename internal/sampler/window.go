package sampler

import (
	"sort"
	"sync"

	"potline/internal/line"
	"potline/internal/model"
)

type Window struct {
	PotID         string         `json:"pot_id"`
	Revision      model.Revision `json:"revision"`
	StartSequence int64          `json:"start_sequence"`
	Samples       []line.Sample  `json:"samples"`
}

type WindowStore struct {
	mu       sync.RWMutex
	samples  map[string][]line.Sample
	revision map[string]model.Revision
	limit    int
}

func NewWindowStore(limit int) *WindowStore {
	if limit < 3 {
		limit = 12
	}
	return &WindowStore{samples: make(map[string][]line.Sample), revision: make(map[string]model.Revision), limit: limit}
}

func (w *WindowStore) Add(sample line.Sample) {
	w.mu.Lock()
	defer w.mu.Unlock()
	values := append([]line.Sample(nil), w.samples[sample.PotID]...)
	values = append(values, sample)
	if len(values) > w.limit {
		values = values[len(values)-w.limit:]
	}
	w.samples[sample.PotID] = values
}

func (w *WindowStore) Bind(potID string, revision model.Revision, startSequence int64) {
	w.mu.Lock()
	w.revision[potID] = revision
	w.mu.Unlock()
}

func (w *WindowStore) WindowAfter(potID string, revision model.Revision, startSequence int64) Window {
	w.mu.RLock()
	defer w.mu.RUnlock()
	result := Window{PotID: potID, Revision: revision, StartSequence: startSequence}
	bound, ok := w.revision[potID]
	if !ok || !bound.Same(revision) {
		return result
	}
	for _, sample := range w.samples[potID] {
		if sample.Sequence > startSequence {
			result.Samples = append(result.Samples, sample)
		}
	}
	sort.Slice(result.Samples, func(i, j int) bool { return result.Samples[i].Sequence < result.Samples[j].Sequence })
	return result
}

func (w *WindowStore) Latest(potID string) []line.Sample {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return append([]line.Sample(nil), w.samples[potID]...)
}
