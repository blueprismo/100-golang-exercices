// Exercise: Basic HTTP Server
// Serve "Hello web World!" using net/http with an explicit ServeMux and ReadHeaderTimeout.

package main

import (
	"io"
	"log"
	"net/http"
	"time"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	_, _ = io.WriteString(w, "Hello web World!\n")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", helloHandler)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
