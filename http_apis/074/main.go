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
