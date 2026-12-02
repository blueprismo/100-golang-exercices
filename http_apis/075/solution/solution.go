// Exercise: Multiple HTTP routes with HandleFunc
// Register multiple routes on a ServeMux using HandleFunc.

package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func handler1(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from HandleFunc #1")
}

func handler2(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from HandleFunc #2")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /handler1", handler1)
	mux.HandleFunc("GET /handler2", handler2)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
