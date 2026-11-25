package storage

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) *LocalStorage {
	return &LocalStorage{root: root}
}

func (s *LocalStorage) path(hash [32]byte) string {
	shard := fmt.Sprintf("shard-%03d", hash[0])
	name := hex.EncodeToString(hash[:])
	return filepath.Join(s.root, shard, name)
}

func (s *LocalStorage) Has(hash [32]byte) (bool, error) {
	_, err := os.Stat(s.path(hash))
	if err == nil {
		return true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func (s *LocalStorage) Put(hash [32]byte, data []byte) error {
	p := s.path(hash)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}

func (s *LocalStorage) Get(hash [32]byte) ([]byte, error) {
	return os.ReadFile(s.path(hash))
}
