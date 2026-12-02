// Exercise: Creating a JSON API with net/http
// Serve a JSON array using Go 1.27's encoding/json/v2.MarshalWrite.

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
	animals := []Animal{
		{Name: "Alice", Type: "Cat"},
		{Name: "Bob", Type: "Cat"},
		{Name: "Trinity", Type: "Dog"},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.MarshalWrite(w, animals); err != nil {
		http.Error(w, "failed to encode animals", http.StatusInternalServerError)
	}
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
