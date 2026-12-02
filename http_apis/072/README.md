# Exercise 72: Basic HTTP Server

## Introduction to net/http

Go's `net/http` package makes it incredibly easy to create web servers. You can build a complete HTTP server with just a few lines of code.

## Simple HTTP Server

```go
package main

import (
    "net/http"
    "io"
)

func handler(w http.ResponseWriter, r *http.Request) {
    io.WriteString(w, "Hello, Web!")
}

func main() {
    http.HandleFunc("/", handler)
    http.ListenAndServe(":8080", nil)
}
```

## Key Components

**Handler Function:**
- Takes `http.ResponseWriter` and `*http.Request`
- Writes response back to client

**http.HandleFunc():**
- Registers a handler for a URL pattern

**http.ListenAndServe():**
- Starts the server on specified port

## Testing Your Server

Once running, test with:
- **Browser**: http://localhost:8080
- **curl**: `curl http://localhost:8080`
- **wget**: `wget -qO- http://localhost:8080`

## Your Task

Create a simple HTTP server that:
1. Responds with "Hello web World" 
2. Uses the `net/http` package
3. Runs on any port you choose
4. Can be tested with a browser or curl

This is the foundation of web development in Go!

<!-- starter:start -->
```go
// Exercise: Basic HTTP Server
// Start an HTTP server on :8080 that responds with "Hello web World!" on "/".
// Docs: https://pkg.go.dev/net/http

package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	// TODO: Register a handler for "/" and start an HTTP server on ":8080".
	_, _, _ = http.HandleFunc, io.WriteString, log.Fatal
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
