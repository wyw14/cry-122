package line

import (
	"sort"
	"sync"
	"time"
)

type Sample struct {
	PotID       string    `json:"pot_id"`
	Segment     string    `json:"segment"`
	Sequence    int64     `json:"sequence"`
	Voltage     float64   `json:"voltage"`
	Current     float64   `json:"current"`
	Temperature float64   `json:"temperature"`
	CapturedAt  time.Time `json:"captured_at"`
}

type SegmentSnapshot struct {
	Segment    string               `json:"segment"`
	Samples    map[string]Sample    `json:"samples"`
	Voltages   map[string][]float64 `json:"voltages"`
	CapturedAt time.Time            `json:"captured_at"`
}

type Aggregator struct {
	mu       sync.RWMutex
	segments map[string]SegmentSnapshot
}

func NewAggregator() *Aggregator {
	return &Aggregator{segments: make(map[string]SegmentSnapshot)}
}

func (a *Aggregator) Update(batch []Sample) []SegmentSnapshot {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, sample := range batch {
		snapshot := a.segments[sample.Segment]
		if snapshot.Samples == nil {
			snapshot = SegmentSnapshot{
				Segment:  sample.Segment,
				Samples:  make(map[string]Sample),
				Voltages: make(map[string][]float64),
			}
		}
		snapshot.Samples[sample.PotID] = sample
		window := append([]float64(nil), snapshot.Voltages[sample.PotID]...)
		window = append(window, sample.Voltage)
		if len(window) > 12 {
			window = window[len(window)-12:]
		}
		snapshot.Voltages[sample.PotID] = window
		if sample.CapturedAt.After(snapshot.CapturedAt) {
			snapshot.CapturedAt = sample.CapturedAt
		}
		a.segments[sample.Segment] = snapshot
	}
	return a.snapshotsLocked()
}

func (a *Aggregator) Snapshots() []SegmentSnapshot {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.snapshotsLocked()
}

func (a *Aggregator) snapshotsLocked() []SegmentSnapshot {
	result := make([]SegmentSnapshot, 0, len(a.segments))
	for _, snapshot := range a.segments {
		copySnapshot := SegmentSnapshot{
			Segment:    snapshot.Segment,
			Samples:    make(map[string]Sample, len(snapshot.Samples)),
			Voltages:   make(map[string][]float64, len(snapshot.Voltages)),
			CapturedAt: snapshot.CapturedAt,
		}
		for id, sample := range snapshot.Samples {
			copySnapshot.Samples[id] = sample
		}
		for id, values := range snapshot.Voltages {
			copySnapshot.Voltages[id] = append([]float64(nil), values...)
		}
		result = append(result, copySnapshot)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Segment < result[j].Segment })
	return result
}
