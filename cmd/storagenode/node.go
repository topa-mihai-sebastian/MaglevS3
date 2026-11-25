package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/storage"
)

type Node struct {
	store *storage.LocalStorage
}

func parseHash(w http.ResponseWriter, r *http.Request) ([32]byte, bool) {
	var h [32]byte
	b, err := hex.DecodeString(r.PathValue("hash"))

	if err != nil || len(b) != 32 {
		http.Error(w, "Invalid hash", http.StatusBadRequest)
		return h, false
	}
	copy(h[:], b)
	return h, true
}

func (n *Node) put(w http.ResponseWriter, r *http.Request) {
	h, ok := parseHash(w, r)
	if !ok {
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if sha256.Sum256(data) != h {
		http.Error(w, "hash mismatch", http.StatusBadRequest)
		return
	}

	err = n.store.Put(h, data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (n *Node) get(w http.ResponseWriter, r *http.Request) {
	h, ok := parseHash(w, r)
	if !ok {
		return
	}
	data, err := n.store.Get(h)
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write(data)
}

func (n *Node) head(w http.ResponseWriter, r *http.Request) {
	h, ok := parseHash(w, r)
	if !ok {
		return
	}
	exists, err := n.store.Has(h)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":9000"
	}
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = "node-data"
	}

	n := &Node{store: storage.NewLocalStorage(dir)}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /chunks/{hash}", n.put)
	mux.HandleFunc("GET /chunks/{hash}", n.get)
	mux.HandleFunc("HEAD /chunks/{hash}", n.head)

	log.Printf("storage node listening on %s, data in %s", addr, dir)
	log.Fatal(http.ListenAndServe(addr, mux))
}
