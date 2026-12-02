// Exercise: Resilient HTTP Client with the Standard Library
// Create an *http.Client with a timeout, build a request with context.WithTimeout
// via http.NewRequestWithContext, execute it, close resp.Body with defer,
// check resp.StatusCode, and print the response status and body length.

package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

func main() {
	// TODO: Create a 5-second timeout context and an &http.Client{Timeout: 5 * time.Second},
	// fetch "https://go.dev", defer resp.Body.Close(), and read the response body.
	_, _, _, _, _ = context.WithTimeout, http.NewRequestWithContext, io.ReadAll, log.Fatal, time.Second
	fmt.Println("TODO")
}
