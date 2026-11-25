package storage

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type RemoteStorage struct {
	baseURL string
	client  *http.Client
}

func NewRemoteStorage(baseURL string) *RemoteStorage {
	return &RemoteStorage{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *RemoteStorage) url(hash [32]byte) string {
	return s.baseURL + "/chunks/" + hex.EncodeToString(hash[:])
}

func (s *RemoteStorage) Put(hash [32]byte, data []byte) error {
	req, err := http.NewRequest(http.MethodPut, s.url(hash), bytes.NewReader(data))
	if err != nil {
		return err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("put chunk: node returned %s", resp.Status)
	}
	return nil
}

func (s *RemoteStorage) Get(hash [32]byte) ([]byte, error) {
	resp, err := s.client.Get(s.url(hash))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, os.ErrNotExist
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get chunk: returned %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

func (s *RemoteStorage) Has(hash [32]byte) (bool, error) {
	resp, err := s.client.Head(s.url(hash))

	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("has chunk: node returned %s", resp.Status)
	}
}
