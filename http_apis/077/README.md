# Exercise 77: ServeMux with Stateful Handlers

## Concurrency-Safe Stateful `http.Handler`

Each incoming HTTP request in Go runs in its own goroutine. If a stateful handler mutates a struct field (like incrementing a request counter), using a plain `int` creates a **data race**.

Use `sync/atomic.Int64` (typed atomics, introduced in Go 1.19) to update the counter safely without locks:

```go
type Counter struct {
    n atomic.Int64
}

func (ctr *Counter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    count := ctr.n.Add(1)
    fmt.Fprintf(w, "counter = %d\n", count)
}
```

## Your Task

1. Instantiate `ctr := new(Counter)`.
2. Register it at `"GET /counter"` on your `ServeMux` using `mux.Handle`.
3. Run the server (even with `go run -race`) and refresh `http://localhost:8080/counter` to see it increment safely.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
