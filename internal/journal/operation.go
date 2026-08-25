package journal

import (
	"errors"
	"path/filepath"
	"time"

	"potline/internal/model"
)

type OperationStep struct {
	Operation model.Revision `json:"operation"`
	Resource  string         `json:"resource"`
	Owner     string         `json:"owner"`
	Delta     float64        `json:"delta"`
	AppliedAt time.Time      `json:"applied_at"`
	Reverted  bool           `json:"reverted"`
}

func (s *Store) SaveOperationSteps(operation model.Revision, steps []OperationStep) error {
	if err := operation.Validate(); err != nil {
		return err
	}
	if len(steps) == 0 {
		return errors.New("operation has no steps")
	}
	for _, step := range steps {
		if !step.Operation.Same(operation) || step.Resource == "" || step.Owner == "" {
			return errors.New("operation step identity is inconsistent")
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSONAtomic(filepath.Join(s.root, "operations", string(operation.ID)+".json"), steps)
}

func (s *Store) OperationSteps(operationID model.Identity) ([]OperationStep, error) {
	data, err := s.fs.ReadFile(filepath.Join(s.root, "operations", string(operationID)+".json"))
	if err != nil {
		return nil, err
	}
	var steps []OperationStep
	if err := decodeJSON(data, &steps); err != nil {
		return nil, err
	}
	return steps, nil
}
