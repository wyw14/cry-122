package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"potline/internal/model"
)

type Filesystem interface {
	MkdirAll(string, os.FileMode) error
	WriteFile(string, []byte, os.FileMode) error
	ReadFile(string) ([]byte, error)
	Rename(string, string) error
	OpenFile(string, int, os.FileMode) (*os.File, error)
}

type OSFilesystem struct{}

func (OSFilesystem) MkdirAll(path string, mode os.FileMode) error {
	return os.MkdirAll(path, mode)
}

func (OSFilesystem) WriteFile(path string, data []byte, mode os.FileMode) error {
	return os.WriteFile(path, data, mode)
}

func (OSFilesystem) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func (OSFilesystem) Rename(oldPath, newPath string) error {
	return os.Rename(oldPath, newPath)
}

func (OSFilesystem) OpenFile(path string, flag int, mode os.FileMode) (*os.File, error) {
	return os.OpenFile(path, flag, mode)
}

type Store struct {
	root string
	fs   Filesystem
	mu   sync.Mutex
}

func NewStore(root string) (*Store, error) {
	return NewStoreWithFilesystem(root, OSFilesystem{})
}

func NewStoreWithFilesystem(root string, fs Filesystem) (*Store, error) {
	if root == "" {
		return nil, errors.New("journal root is empty")
	}
	if fs == nil {
		return nil, errors.New("journal filesystem is nil")
	}
	for _, name := range []string{"events", "evidence", "snapshots", "operations", "receipts"} {
		if err := fs.MkdirAll(filepath.Join(root, name), 0o755); err != nil {
			return nil, err
		}
	}
	return &Store{root: root, fs: fs}, nil
}

func (s *Store) Root() string {
	return s.root
}

func (s *Store) writeJSONAtomic(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	temporary := path + ".pending"
	if err := s.fs.WriteFile(temporary, data, 0o644); err != nil {
		return err
	}
	return s.fs.Rename(temporary, path)
}

func (s *Store) ReadSnapshot(name string, target any) error {
	data, err := s.fs.ReadFile(filepath.Join(s.root, "snapshots", name+".json"))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

func (s *Store) SaveSnapshot(name string, value any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeJSONAtomic(filepath.Join(s.root, "snapshots", name+".json"), value)
}

func validateEvent(event model.Event) error {
	if event.ID == "" || event.Kind == "" || event.Aggregate == "" {
		return errors.New("event identity, kind and aggregate are required")
	}
	return event.Revision.Validate()
}
