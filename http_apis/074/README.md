# Exercise 74: HTTP Handler Interface

## Understanding http.Handler Interface

The `http.Handler` interface is at the core of Go's HTTP handling. Any type that implements this interface can handle HTTP requests.

## The Handler Interface

```go
type Handler interface {
    ServeHTTP(ResponseWriter, *Request)
}
```

Any type with a `ServeHTTP` method automatically implements this interface.

## Creating Custom Handlers

**Method 1: Custom Type**
```go
type MyHandler struct{}

func (h MyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello from custom handler!")
}
```

**Method 2: Handler Function**
```go
func myHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello from handler function!")
}

// Convert function to Handler using http.HandlerFunc
handler := http.HandlerFunc(myHandler)
```

## Handler vs HandlerFunc

- **http.Handler**: Interface requiring ServeHTTP method
- **http.HandlerFunc**: Type that converts functions to handlers
- **http.HandleFunc()**: Convenience function for registering handlers

## Your Task

This exercise focuses on understanding the `http.Handler` interface:
1. Create a custom type that implements `http.Handler`
2. Implement the `ServeHTTP` method
3. Understand how this interface enables flexible HTTP handling

This builds foundation knowledge for more advanced HTTP middleware and routing.

<!-- starter:start -->
```go
// Exercise: The http.Handler interface and http.HandlerFunc adapter
// Create a function myCustomHandler(w http.ResponseWriter, r *http.Request),
// wrap it with http.HandlerFunc(myCustomHandler), and pass it to an HTTP server on :8080.

package main

import (
	"fmt"
	"log"
	"net/http"
)

// TODO: Define myCustomHandler(w http.ResponseWriter, r *http.Request).

func main() {
	// TODO: Wrap myCustomHandler with http.HandlerFunc and start the server on ":8080".
	_, _ = http.ListenAndServe, log.Fatal
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: The http.Handler interface and http.HandlerFunc adapter
// Any function matching func(http.ResponseWriter, *http.Request) can be converted
// into an http.Handler by wrapping it with http.HandlerFunc.

package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func myCustomHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from myCustomHandler!")
}

func main() {
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           http.HandlerFunc(myCustomHandler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
```
<!-- solution:end -->

</details>
