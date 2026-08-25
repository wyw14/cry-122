package sampler

import (
	"context"
	"errors"
	"sync"

	"potline/internal/line"
)

func (i *Ingestor) IngestBatch(ctx context.Context, samples []line.Sample) ([]line.Sample, error) {
	if len(samples) == 0 {
		return nil, errors.New("sample batch is empty")
	}
	samples = CloneBatch(samples)
	results := make([]line.Sample, len(samples))
	errorsByIndex := make([]error, len(samples))
	var group sync.WaitGroup
	for index, sample := range samples {
		index, sample := index, sample
		group.Add(1)
		go func() {
			defer group.Done()
			select {
			case <-ctx.Done():
				errorsByIndex[index] = ctx.Err()
				return
			default:
			}
			result, err := i.Ingest(sample)
			results[index] = result
			errorsByIndex[index] = err
		}()
	}
	group.Wait()
	return results, errors.Join(errorsByIndex...)
}

func GroupBySegment(samples []line.Sample) map[string][]line.Sample {
	result := make(map[string][]line.Sample)
	for _, sample := range samples {
		result[sample.Segment] = append(result[sample.Segment], sample)
	}
	return result
}

func CloneBatch(samples []line.Sample) []line.Sample {
	result := make([]line.Sample, len(samples))
	copy(result, samples)
	return result
}
