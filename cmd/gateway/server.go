package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/auth"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/chunker"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/db"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/storage"
	"gorm.io/gorm"
)

type Server struct {
	hostname string
	store    storage.Storage
	db       *gorm.DB
	auth     *auth.Verifier
}

func (s *Server) currentUser(w http.ResponseWriter, r *http.Request) (int64, bool) {
	u, err := s.auth.UserFromRequest(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return 0, false
	}
	id, err := db.EnsureUser(s.db, u.ID, u.Username)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return 0, false
	}
	return id, true
}

func (s *Server) hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello from %s\n", s.hostname)
}

func fileName(w http.ResponseWriter, r *http.Request) (string, bool) {
	name := r.PathValue("name")
	if name == "" {
		http.Error(w, "missing file name", http.StatusBadRequest)
		return "", false
	}
	return name, true
}

func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	name, ok := fileName(w, r)
	if !ok {
		return
	}
	var hashes [][32]byte

	err := chunker.Split(r.Body, func(c chunker.Chunk) error {
		exists, err := s.store.Has(c.Hash)
		if err != nil {
			return err
		}
		if !exists {
			err := s.store.Put(c.Hash, c.Data)
			if err != nil {
				return err
			}
		}
		hashes = append(hashes, c.Hash)
		return nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = db.SaveUpload(s.db, ownerID, name, hashes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "%s: %d chunks\n", name, len(hashes))
}

func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	name, ok := fileName(w, r)
	if !ok {
		return
	}

	hashes, found, err := db.GetManifest(s.db, ownerID, name)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if !found {
		http.NotFound(w, r)
		return
	}

	for _, h := range hashes {
		data, err := s.store.Get(h)
		if err != nil {
			log.Printf("download %s: get chunk %x: %v", name, h, err)
			return
		}
		if sha256.Sum256(data) != h {
			log.Printf("download %s: corrupt chunk %x", name, h)
			return
		}
		if _, err := w.Write(data); err != nil {
			return
		}
	}
}

func (s *Server) deleteFile(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	name, ok := fileName(w, r)
	if !ok {
		return
	}
	found, err := db.DeleteFile(s.db, ownerID, name)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listFiles(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	names, err := db.ListFiles(s.db, ownerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, n := range names {
		fmt.Fprintln(w, n)
	}
}

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	u, err := s.auth.UserFromRequest(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return false
	}
	if !u.IsAdmin() {
		http.Error(w, "forbidden", http.StatusForbidden)
		return false
	}
	return true
}

type shardsResponse struct {
	PerNode map[string]int `json:"per_node"`
	Shards  [][]string     `json:"shards"`
}

func (s *Server) getShards(w http.ResponseWriter, r *http.Request) {
	if !s.requireAdmin(w, r) {
		return
	}

	shards, err := db.LoadShardMap(s.db)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	perNode := map[string]int{}
	for _, nodes := range shards {
		for _, n := range nodes {
			perNode[n]++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(shardsResponse{PerNode: perNode, Shards: shards})
}

type chunkInfo struct {
	Idx   int      `json:"idx"`
	Hash  string   `json:"hash"`
	Shard int      `json:"shard"`
	Nodes []string `json:"nodes"`
}

func (s *Server) getChunks(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := s.currentUser(w, r)
	if !ok {
		return
	}
	name, ok := fileName(w, r)
	if !ok {
		return
	}

	hashes, found, err := db.GetManifest(s.db, ownerID, name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !found {
		http.NotFound(w, r)
		return
	}
	shards, err := db.LoadShardMap(s.db)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var result []chunkInfo
	for i, h := range hashes {
		result = append(result, chunkInfo{
			Idx:   i,
			Hash:  hex.EncodeToString(h[:]),
			Shard: int(h[0]),
			Nodes: shards[h[0]],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
