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
