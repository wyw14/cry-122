package sampler

import (
	"errors"
	"sync"
	"time"

	"potline/internal/line"
	"potline/internal/model"
)

type PotUpdater interface {
	UpdateSample(string, float64, float64, float64, time.Time) (model.PotState, error)
}

type Ingestor struct {
	mu         sync.Mutex
	sequence   map[string]int64
	aggregator *line.Aggregator
	pots       PotUpdater
	windows    *WindowStore
}

func NewIngestor(aggregator *line.Aggregator, pots PotUpdater, windows *WindowStore) *Ingestor {
	return &Ingestor{
		sequence: make(map[string]int64), aggregator: aggregator,
		pots: pots, windows: windows,
	}
}

func (i *Ingestor) Ingest(sample line.Sample) (line.Sample, error) {
	if sample.PotID == "" || sample.Segment == "" {
		return line.Sample{}, errors.New("sample pot and segment are required")
	}
	if sample.Voltage < 0 || sample.Current < 0 {
		return line.Sample{}, errors.New("sample voltage and current must be nonnegative")
	}
	i.mu.Lock()
	next := i.sequence[sample.PotID] + 1
	if sample.Sequence == 0 {
		sample.Sequence = next
	}
	if sample.Sequence < next {
		i.mu.Unlock()
		return line.Sample{}, errors.New("sample sequence moved backwards")
	}
	i.sequence[sample.PotID] = sample.Sequence
	i.mu.Unlock()
	if sample.CapturedAt.IsZero() {
		sample.CapturedAt = time.Now().UTC()
	}
	if _, err := i.pots.UpdateSample(sample.PotID, sample.Voltage, sample.Current, sample.Temperature, sample.CapturedAt); err != nil {
		return line.Sample{}, err
	}
	i.aggregator.Update([]line.Sample{sample})
	i.windows.Add(sample)
	return sample, nil
}

func (i *Ingestor) LastSequence(potID string) int64 {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.sequence[potID]
}
