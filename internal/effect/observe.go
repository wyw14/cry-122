package effect

import (
	"context"
	"errors"

	"potline/internal/line"
)

func (s *Service) Observe(ctx context.Context, sample line.Sample) (DetectionWindow, *Incident, error) {
	select {
	case <-ctx.Done():
		return DetectionWindow{}, nil, ctx.Err()
	default:
	}
	window := s.detector.Observe(sample)
	if !window.Suspected {
		return window, nil, nil
	}
	incident, err := s.Begin(sample.PotID, sample.Sequence)
	if err != nil {
		return window, nil, err
	}
	return window, &incident, nil
}

func (s *Service) ImportSegmentWindows(snapshot line.SegmentSnapshot) ([]DetectionWindow, error) {
	if snapshot.Segment == "" {
		return nil, errors.New("segment snapshot is missing identity")
	}
	result := make([]DetectionWindow, 0, len(snapshot.Voltages))
	for potID, values := range snapshot.Voltages {
		result = append(result, s.detector.Import(potID, values))
	}
	return result, nil
}
