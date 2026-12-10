package main

import (
	"log"
	"net/http"
	"os"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/auth"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/db"
	"github.com/topa-mihai-sebastian/MaglevS3/internal/storage"
)

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	hostname, _ := os.Hostname()
	issuer := os.Getenv("KEYCLOAK_ISSUER")
	if issuer == "" {
		issuer = "http://localhost:8180/realms/maglev"
	}

	jwksURL := os.Getenv("KEYCLOAK_JWKS_URL")
	if jwksURL == "" {
		jwksURL =
			"http://localhost:8180/realms/maglev/protocol/openid-connect/certs"
	}

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		dsn = "host=localhost user=maglev password=maglev dbname=maglev port=5432 sslmode=disable"
	}

	conn, err := db.Open(dsn)
	if err != nil {
		log.Fatal(err)
	}

	shardMap, err := db.LoadShardMap(conn)
	if err != nil {
		log.Fatalf("%v (run rebalancer?)", err)
	}

	urls, err := db.NodeURLs(conn)
	if err != nil {
		log.Fatal(err)
	}

	store, err := storage.NewShardedStorage(shardMap, urls)
	if err != nil {
		log.Fatal(err)
	}

	s := &Server{
		hostname: hostname,
		store:    store,
		db:       conn,
		auth:     auth.NewVerifier(issuer, jwksURL),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", s.hello)
	mux.HandleFunc("PUT /files/{name}", s.upload)
	mux.HandleFunc("GET /files/{name}", s.download)
	mux.HandleFunc("DELETE /files/{name}", s.deleteFile)
	mux.HandleFunc("GET /files", s.listFiles)
	mux.HandleFunc("GET /files/{name}/chunks", s.getChunks)
	// admin only
	mux.HandleFunc("GET /shards", s.getShards)

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
