package storage

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestLocalStorage(t *testing.T) {
	s := NewLocalStorage(t.TempDir())
	data := []byte("salut")
	h := sha256.Sum256(data)

	found, err := s.Has(h)
	if err != nil {
		t.Fatalf("Has: %v", err)
	}
	if found {
		t.Fatal("chunk exists before Put")
	}

	if err := s.Put(h, data); err != nil {
		t.Fatalf("Put: %v", err)
	}

	found, err = s.Has(h)
	if err != nil {
		t.Fatalf("Has: %v", err)
	}
	if !found {
		t.Fatal("chunk missing after Put")
	}

	recv, err := s.Get(h)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !bytes.Equal(recv, data) {
		t.Fatalf("got %q, want %q", recv, data)
	}
}
