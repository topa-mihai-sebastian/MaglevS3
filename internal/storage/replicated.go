package storage

import (
	"crypto/sha256"
	"fmt"
)

type ReplicatedStorage struct {
	replicas []Storage
	quorum   int
}

func NewReplicatedStorage(replicas []Storage) *ReplicatedStorage {
	return &ReplicatedStorage{
		replicas: replicas,
		quorum:   len(replicas)/2 + 1,
	}
}

func (s *ReplicatedStorage) Get(hash [32]byte) ([]byte, error) {
	var lastErr error

	for _, r := range s.replicas {
		data, err := r.Get(hash)
		if err != nil {
			lastErr = err
			continue
		}
		if sha256.Sum256(data) != hash {
			lastErr = fmt.Errorf("corrupt chunk on replica")
			continue
		}
		return data, nil
	}
	return nil, lastErr
}

func (s *ReplicatedStorage) Put(hash [32]byte, data []byte) error {
	count := 0
	results := make(chan error, len(s.replicas))
	var lastErr error

	for _, r := range s.replicas {
		go func(r Storage) {
			results <- r.Put(hash, data)
		}(r)
	}

	for range s.replicas {
		err := <-results
		if err != nil {
			lastErr = err
		} else {
			count++
		}
	}

	if count >= s.quorum {
		return nil
	}

	return fmt.Errorf("put: %d|%d replicas ok: %w", count, len(s.replicas), lastErr)
}

func (s *ReplicatedStorage) Has(hash [32]byte) (bool, error) {
	count := 0
	results := make(chan bool, len(s.replicas))

	for _, r := range s.replicas {
		go func(r Storage) {
			exists, err := r.Has(hash)
			results <- exists && err == nil
		}(r)
	}

	for range s.replicas {
		exists := <-results
		if exists {
			count++
		}
	}

	return count >= s.quorum, nil
}
