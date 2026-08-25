package effect

import (
	"sync"

	"potline/internal/line"
)

type DetectionWindow struct {
	PotID     string    `json:"pot_id"`
	Samples   []float64 `json:"samples"`
	Suspected bool      `json:"suspected"`
}

type Detector struct {
	mu      sync.RWMutex
	windows map[string][]float64
	limit   int
}

func NewDetector(limit int) *Detector {
	if limit < 3 {
		limit = 8
	}
	return &Detector{windows: make(map[string][]float64), limit: limit}
}

func (d *Detector) Observe(sample line.Sample) DetectionWindow {
	d.mu.Lock()
	values := append([]float64(nil), d.windows[sample.PotID]...)
	values = append(values, sample.Voltage)
	if len(values) > d.limit {
		values = values[len(values)-d.limit:]
	}
	d.windows[sample.PotID] = append([]float64(nil), values...)
	result := DetectionWindow{PotID: sample.PotID, Samples: append([]float64(nil), values...), Suspected: suspected(values)}
	d.mu.Unlock()
	return result
}

func (d *Detector) Import(potID string, values []float64) DetectionWindow {
	d.mu.Lock()
	owned := append([]float64(nil), values...)
	if len(owned) > d.limit {
		owned = owned[len(owned)-d.limit:]
	}
	d.windows[potID] = owned
	result := DetectionWindow{PotID: potID, Samples: append([]float64(nil), owned...), Suspected: suspected(owned)}
	d.mu.Unlock()
	return result
}

func (d *Detector) Window(potID string) DetectionWindow {
	d.mu.RLock()
	defer d.mu.RUnlock()
	values := append([]float64(nil), d.windows[potID]...)
	return DetectionWindow{PotID: potID, Samples: values, Suspected: suspected(values)}
}

func suspected(values []float64) bool {
	if len(values) < 3 {
		return false
	}
	high := 0
	for _, value := range values {
		if value >= 12 {
			high++
		}
	}
	return high >= 2
}
