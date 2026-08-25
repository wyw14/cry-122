package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"time"

	"potline/internal/model"
)

type EvidenceRecord struct {
	ID          model.Identity `json:"id"`
	OperationID model.Identity `json:"operation_id"`
	PotID       string         `json:"pot_id"`
	Kind        string         `json:"kind"`
	SHA256      string         `json:"sha256"`
	Size        int            `json:"size"`
	StoredAt    time.Time      `json:"stored_at"`
}

func (s *Store) SaveEvidence(operationID model.Identity, potID, kind string, payload []byte, now time.Time) (EvidenceRecord, error) {
	if operationID == "" || potID == "" || kind == "" {
		return EvidenceRecord{}, errors.New("evidence operation, pot and kind are required")
	}
	if len(payload) == 0 {
		return EvidenceRecord{}, errors.New("evidence payload is empty")
	}
	sum := sha256.Sum256(payload)
	record := EvidenceRecord{
		ID: model.NewIdentity("proof"), OperationID: operationID,
		PotID: potID, Kind: kind, SHA256: hex.EncodeToString(sum[:]),
		Size: len(payload), StoredAt: now.UTC(),
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	payloadPath := filepath.Join(s.root, "evidence", string(record.ID)+".bin")
	if err := s.fs.WriteFile(payloadPath, payload, 0o644); err != nil {
		return EvidenceRecord{}, err
	}
	recordPath := filepath.Join(s.root, "evidence", string(record.ID)+".json")
	if err := s.writeJSONAtomic(recordPath, record); err != nil {
		return EvidenceRecord{}, err
	}
	return record, nil
}

func (s *Store) Evidence(id model.Identity) (EvidenceRecord, []byte, error) {
	var record EvidenceRecord
	if id == "" {
		return record, nil, errors.New("evidence identity is empty")
	}
	metadata, err := s.fs.ReadFile(filepath.Join(s.root, "evidence", string(id)+".json"))
	if err != nil {
		return record, nil, err
	}
	if err := decodeJSON(metadata, &record); err != nil {
		return record, nil, err
	}
	payload, err := s.fs.ReadFile(filepath.Join(s.root, "evidence", string(id)+".bin"))
	if err != nil {
		return record, nil, err
	}
	sum := sha256.Sum256(payload)
	if hex.EncodeToString(sum[:]) != record.SHA256 {
		return record, nil, errors.New("evidence digest mismatch")
	}
	return record, payload, nil
}

func decodeJSON(data []byte, target any) error {
	if len(data) == 0 {
		return errors.New("empty json payload")
	}
	return jsonUnmarshal(data, target)
}
