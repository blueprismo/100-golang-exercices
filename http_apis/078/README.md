# Exercise 78: Creating a JSON API with `net/http`

## Streaming JSON Responses with `encoding/json/v2`

When serving JSON from an HTTP handler:

1. Set the `Content-Type: application/json` header **before** writing the body.
2. Stream the JSON directly to `http.ResponseWriter` using Go 1.27's **`json.MarshalWrite(w, value)`** from `encoding/json/v2` (or `json.NewEncoder(w).Encode(value)` in v1).
3. Always check and handle encoding errors.

## Your Task

Implement `animalsHandler` to return a JSON array of 3 `Animal` structs with `Content-Type: application/json` and test it via `curl -i http://localhost:8080/`.

<!-- starter:start -->
```go
// Exercise: Creating a JSON API with net/http
// Define an Animal struct (Name, Type), create a handler that sets Content-Type: application/json
// and encodes a slice of 3 animals to the ResponseWriter, and serve it on :8080.

package main

import (
	"encoding/json/v2"
	"log"
	"net/http"
	"time"
)

type Animal struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

func animalsHandler(w http.ResponseWriter, r *http.Request) {
	// TODO: Set Content-Type header to "application/json" and write JSON-encoded animals using json.MarshalWrite.
	_, _ = w, json.MarshalWrite
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", animalsHandler)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Listening on http://localhost:8080")
	log.Fatal(srv.ListenAndServe())
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Creating a JSON API with net/http
// Serve a JSON array using Go 1.27's encoding/json/v2.MarshalWrite.

package main

import (
	"encoding/json/v2"
	"log"
	"net/http"
	"time"
)

type Animal struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

func animalsHandler(w http.ResponseWriter, r *http.Request) {
	animals := []Animal{
		{Name: "Alice", Type: "Cat"},
		{Name: "Bob", Type: "Cat"},
		{Name: "Trinity", Type: "Dog"},
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.MarshalWrite(w, animals); err != nil {
		http.Error(w, "failed to encode animals", http.StatusInternalServerError)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", animalsHandler)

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
