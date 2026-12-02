# Exercise 73: Dynamic HTTP Routes & Path Parameters

## Enhanced `net/http.ServeMux` Routing (Go 1.22+)

Go's standard library `http.ServeMux` natively supports HTTP method matching and named path parameters — no third-party router needed for common REST patterns:

```go
mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
    name := html.EscapeString(r.PathValue("name"))
    fmt.Fprintf(w, "Hello, %s!\n", name)
})
```

Always escape untrusted path input with `html.EscapeString` when echoing it back, and configure `ReadHeaderTimeout` on `&http.Server{...}` to protect against Slowloris attacks.

## Your Task

1. Register `"GET /bar"` echoing the escaped `r.URL.Path`.
2. Register `"GET /hello/{name}"` extracting `r.PathValue("name")` and greeting the caller.
3. Test with `curl http://localhost:8080/bar` and `curl http://localhost:8080/hello/Gopher`.

<!-- starter:start -->
```go
// Exercise: Dynamic HTTP routes
// Serve "/bar" and dynamically echo the requested path (safely HTML-escaped),
// AND handle "/hello/{name}" using Go 1.22+ path parameters with r.PathValue("name").

package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// TODO: Register "GET /bar" echoing r.URL.Path, and "GET /hello/{name}" using r.PathValue("name").
	_, _, _ = fmt.Fprintf, html.EscapeString, log.Fatal
	_ = mux
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Dynamic HTTP routes
// Echo the request path dynamically and extract path parameters with Go 1.22+ ServeMux patterns.

package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"time"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /bar", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, %q\n", html.EscapeString(r.URL.Path))
	})

	// Go 1.22+ enhanced routing supports named wildcards directly in the standard library:
	mux.HandleFunc("GET /hello/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := html.EscapeString(r.PathValue("name"))
		fmt.Fprintf(w, "Hello, %s!\n", name)
	})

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
