// Exercise: ServeMux with stateful handlers
// Counter implements http.Handler via ServeHTTP.
// Because HTTP handlers run concurrently across goroutines, use sync/atomic.Int64
// so incrementing the counter is race-free.
// Register a *Counter at "/counter" using mux.Handle.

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

	// TODO: Create ctr := new(Counter) and register it at "/counter" with mux.Handle.
	_ = new(Counter)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
