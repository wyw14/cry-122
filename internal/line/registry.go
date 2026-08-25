package line

import (
	"errors"
	"sort"
	"sync"
	"time"

	"potline/internal/model"
)

type State struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Generation model.Revision  `json:"generation"`
	PotIDs     []string        `json:"pot_ids"`
	Segments   map[string]bool `json:"segments"`
}

type Registry struct {
	mu    sync.RWMutex
	lines map[string]State
}

func NewRegistry(now time.Time) *Registry {
	r := &Registry{lines: make(map[string]State)}
	r.AddLine("L1", "North Potline", []string{"P12", "P24", "P31", "P32"}, now)
	return r
}

func (r *Registry) AddLine(id, name string, pots []string, now time.Time) error {
	if id == "" || name == "" || len(pots) == 0 {
		return errors.New("line identity, name and pots are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.lines[id]; exists {
		return errors.New("line already exists")
	}
	potIDs := append([]string(nil), pots...)
	sort.Strings(potIDs)
	r.lines[id] = State{
		ID: id, Name: name, Generation: model.NewRevision("line", 1, now),
		PotIDs: potIDs, Segments: map[string]bool{"north": true, "south": true},
	}
	return nil
}

func (r *Registry) Lines() []State {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]State, 0, len(r.lines))
	for _, state := range r.lines {
		state.PotIDs = append([]string(nil), state.PotIDs...)
		state.Segments = cloneFlags(state.Segments)
		out = append(out, state)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (r *Registry) Generation(lineID string) (model.Revision, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	state, ok := r.lines[lineID]
	return state.Generation, ok
}

func cloneFlags(source map[string]bool) map[string]bool {
	result := make(map[string]bool, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}
