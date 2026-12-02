# Exercise 75: Multiple HTTP Routes with HandleFunc

## Multiple Route Handling

Real web applications need multiple routes. Go's `http.HandleFunc()` lets you register different handlers for different URL patterns.

## Registering Multiple Routes

```go
func main() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/about", aboutHandler)
    http.HandleFunc("/contact", contactHandler)
    
    http.ListenAndServe(":8080", nil)
}
```

## Handler Function Signature

All handler functions must match this signature:
```go
func handlerName(w http.ResponseWriter, r *http.Request) {
    // Handle the request
}
```

## DefaultServeMux

When you use `http.HandleFunc()` and `http.ListenAndServe()` with `nil`, Go uses the `DefaultServeMux` (default HTTP request multiplexer) to route requests.

## Route Patterns

- **Exact match**: `/users` matches only `/users`
- **Prefix match**: `/static/` matches `/static/css/style.css`
- **Root pattern**: `/` matches everything not matched by other patterns

## Your Task

Create an HTTP server with multiple routes:
1. Create `handler_1` function that writes "Hello from HandleFunc #1"
2. Create `handler_2` function that writes "Hello from HandleFunc #2"
3. Register both handlers for different URL patterns
4. Test that each route works correctly

## Testing Multiple Routes

Visit different URLs to test:
- Each route should respond with its specific message
- Different handlers for different paths

This demonstrates building multi-page web applications.

<!-- starter:start -->
```go
// Exercise: Multiple HTTP routes with HandleFunc
// Create two handler functions (handler1 and handler2) and register them on
// "/handler1" and "/handler2", then start the server on :8080.

package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler1(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from HandleFunc #1")
}

func handler2(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from HandleFunc #2")
}

func main() {
	// TODO: Register handler1 on "/handler1" and handler2 on "/handler2", then listen on ":8080".
	_, _, _, _ = handler1, handler2, http.HandleFunc, log.Fatal
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
