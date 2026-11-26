package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/db"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/storage"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	hostname, _ := os.Hostname()

	nodes := os.Getenv("STORAGE_NODES")
	if nodes == "" {
		nodes = "http://localhost:9001,http://localhost:9002,http://localhost:9003"
	}

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "host=localhost user=maglev password=maglev dbname=maglev port=5432 sslmode=disable"
	}
	var replicas []storage.Storage
	for _, u := range strings.Split(nodes, ",") {
		replicas = append(replicas, storage.NewRemoteStorage(u))
	}
	conn, err := db.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}
	s := &Server{
		hostname: hostname,
		store:    storage.NewReplicatedStorage(replicas),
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
