// Exercise: ServeMux with stateful handlers
// A struct implementing ServeHTTP satisfies http.Handler and can hold concurrency-safe state.

package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

type Counter struct {
	n atomic.Int64
}

func (ctr *Counter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	count := ctr.n.Add(1)
	fmt.Fprintf(w, "counter = %d\n", count)
}

func main() {
	mux := http.NewServeMux()
	ctr := new(Counter)
	mux.Handle("GET /counter", ctr)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080/counter")
	log.Fatal(srv.ListenAndServe())
}
