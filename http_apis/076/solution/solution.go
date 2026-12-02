// Exercise: Understanding ServeMux
// Always prefer an explicit http.NewServeMux() over the global http.DefaultServeMux.

package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func customHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from customHandler!")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", customHandler)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
