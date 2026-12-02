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
