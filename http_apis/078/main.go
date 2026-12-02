// Exercise: Creating a JSON API with net/http
// Define an Animal struct (Name, Type), create a handler that sets Content-Type: application/json
// and encodes a slice of 3 animals to the ResponseWriter, and serve it on :8080.

package main

import (
	"encoding/json/v2"
	"log"
	"net/http"
	"time"
)

type Animal struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

func animalsHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: Set Content-Type header to "application/json" and write JSON-encoded animals using json.MarshalWrite.
	_, _ = w, json.MarshalWrite
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", animalsHandler)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
