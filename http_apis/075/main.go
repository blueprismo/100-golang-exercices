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
