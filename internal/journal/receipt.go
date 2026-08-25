package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"potline/internal/model"
)

type ReceiptRecord struct {
	ID         model.Identity   `json:"id"`
	Device     string           `json:"device"`
	Kind       model.ActionKind `json:"kind"`
	Sequence   int64            `json:"sequence"`
	ActionKey  string           `json:"action_key"`
	Accepted   bool             `json:"accepted"`
	OccurredAt time.Time        `json:"occurred_at"`
}

func (r ReceiptRecord) Key() string {
	return r.Device + ":" + string(r.Kind) + ":" + fmt.Sprint(r.Sequence)
}

func (s *Store) RecordReceipt(device string, kind model.ActionKind, sequence int64, accepted bool, occurredAt time.Time) (ReceiptRecord, error) {
	if device == "" || kind == "" || sequence < 1 {
		return ReceiptRecord{}, errors.New("receipt identity is incomplete")
	}
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	record := ReceiptRecord{
		ID: model.NewIdentity("receipt"), Device: device, Kind: kind,
		Sequence: sequence, Accepted: accepted, OccurredAt: occurredAt.UTC(),
	}
	record.ActionKey = record.Key()
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, "receipts", device+".jsonl")
	file, err := s.fs.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return ReceiptRecord{}, err
	}
	writeErr := json.NewEncoder(file).Encode(record)
	syncErr := file.Sync()
	closeErr := file.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return ReceiptRecord{}, err
	}
	return record, nil
}

func (s *Store) Receipts(device string) ([]ReceiptRecord, error) {
	file, err := s.fs.OpenFile(filepath.Join(s.root, "receipts", device+".jsonl"), os.O_RDONLY, 0o644)
	if errors.Is(err, os.ErrNotExist) {
		return []ReceiptRecord{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	result := make([]ReceiptRecord, 0, 16)
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			var record ReceiptRecord
			if err := json.Unmarshal(line, &record); err != nil {
				return nil, err
			}
			result = append(result, record)
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}
	return result, nil
}

func jsonUnmarshal(data []byte, target any) error {
	return json.Unmarshal(data, target)
}
