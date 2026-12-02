# Exercise 76: Understanding ServeMux

## What is ServeMux?

`ServeMux` (HTTP request multiplexer) is Go's built-in HTTP router. It matches incoming requests to registered patterns and calls the appropriate handler.

## DefaultServeMux vs Custom ServeMux

**DefaultServeMux** (what you've been using):
```go
http.HandleFunc("/path", handler)  // Registers with DefaultServeMux
http.ListenAndServe(":8080", nil)  // nil = use DefaultServeMux
```

**Custom ServeMux**:
```go
mux := http.NewServeMux()
mux.HandleFunc("/path", handler)
http.ListenAndServe(":8080", mux)  // Use custom mux
```

## Why Use Custom ServeMux?

- **Isolation**: Multiple servers with different routes
- **Testing**: Easier to test with isolated mux
- **Control**: More explicit about routing
- **Security**: DefaultServeMux is global and can be modified by other packages

## Your Task

Create and use a custom ServeMux instead of the DefaultServeMux:
1. Create a new ServeMux with `http.NewServeMux()`
2. Register your handlers with the custom mux
3. Pass the custom mux to `ListenAndServe`

This gives you explicit control over HTTP routing.

<!-- starter:start -->
```go
// Exercise: Understanding ServeMux
// Create your own http.ServeMux with http.NewServeMux(), register customHandler on "/",
// and start an HTTP server using your ServeMux instead of the global DefaultServeMux.

package main

import (
	"fmt"
	"log"
	"net/http"
)

func customHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from customHandler!")
}

func main() {
	// TODO: Create mux := http.NewServeMux(), register "/" -> customHandler, and serve on ":8080".
	_, _, _ = customHandler, http.NewServeMux, log.Fatal
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
