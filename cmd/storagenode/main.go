package main

import (
	"log"
	"net/http"
	"os"

	"github.com/topa-mihai-sebastian/MaglevS3/internal/storage"
)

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
