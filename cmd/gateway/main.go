package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

type Server struct {
	hostname string
}

const chunckSize = 4 << 20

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
	fmt.Fprintf(w, "upload %s\n", name)
}

func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	name, ok := fileName(w, r)
	if !ok {
		return
	}
	fmt.Fprintf(w, "download %s\n", name)
}

func (s *Server) deleteFile(w http.ResponseWriter, r *http.Request) {
	name, ok := fileName(w, r)
	if !ok {
		return
	}
	fmt.Fprintf(w, "delete %s\n", name)
}

func (s *Server) listFiles(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "list files")
}

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	hostname, _ := os.Hostname()
	s := &Server{hostname: hostname}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", s.hello)
	mux.HandleFunc("PUT /files/{name}", s.upload)
	mux.HandleFunc("GET /files/{name}", s.download)
	mux.HandleFunc("DELETE /files/{name}", s.deleteFile)
	mux.HandleFunc("GET /files", s.listFiles)

	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
