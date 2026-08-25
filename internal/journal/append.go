package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"potline/internal/model"
)

func (s *Store) Append(event model.Event) error {
	if err := validateEvent(event); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, "events", event.Aggregate+".jsonl")
	file, err := s.fs.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(file)
	writeErr := encoder.Encode(event)
	syncErr := file.Sync()
	closeErr := file.Close()
	return errors.Join(writeErr, syncErr, closeErr)
}

func (s *Store) Events(aggregate string) ([]model.Event, error) {
	path := filepath.Join(s.root, "events", aggregate+".jsonl")
	file, err := s.fs.OpenFile(path, os.O_RDONLY, 0o644)
	if errors.Is(err, os.ErrNotExist) {
		return []model.Event{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	events := make([]model.Event, 0, 16)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			var event model.Event
			if err := json.Unmarshal(line, &event); err != nil {
				return nil, err
			}
			events = append(events, event)
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}
	return events, nil
}

func (s *Store) AllEvents(aggregates []string) ([]model.Event, error) {
	all := make([]model.Event, 0, len(aggregates)*8)
	for _, aggregate := range aggregates {
		events, err := s.Events(aggregate)
		if err != nil {
			return nil, err
		}
		all = append(all, events...)
	}
	return all, nil
}
