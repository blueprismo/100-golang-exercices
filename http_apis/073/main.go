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
