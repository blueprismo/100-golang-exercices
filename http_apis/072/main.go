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
