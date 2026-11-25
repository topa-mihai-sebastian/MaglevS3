package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/chunker"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/db"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/storage"
	"gorm.io/gorm"
)

type Server struct {
	hostname string
	store    storage.Storage
	db       *gorm.DB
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

	err = db.SaveUpload(s.db, name, hashes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "%s: %d chunks\n", name, len(hashes))
}

func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	name, ok := fileName(w, r)
	if !ok {
		return
	}

	hashes, found, err := db.GetManifest(s.db, name)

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
	name, ok := fileName(w, r)
	if !ok {
		return
	}
	found, err := db.DeleteFile(s.db, name)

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
	names, err := db.ListFiles(s.db)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, n := range names {
		fmt.Fprintln(w, n)
	}
}

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	hostname, _ := os.Hostname()

	node := os.Getenv("STORAGE_NODE")
	if node == "" {
		node = "http://localhost:9000"
	}

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "host=localhost user=maglev password=maglev dbname=maglev port=5432 sslmode=disable"
	}
	conn, err := db.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}
	s := &Server{
		hostname: hostname,
		store:    storage.NewRemoteStorage(node),
		db:       conn,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", s.hello)
	mux.HandleFunc("PUT /files/{name}", s.upload)
	mux.HandleFunc("GET /files/{name}", s.download)
	mux.HandleFunc("DELETE /files/{name}", s.deleteFile)
	mux.HandleFunc("GET /files", s.listFiles)

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
