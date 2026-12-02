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
