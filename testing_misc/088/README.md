# Exercise 88: HTTP Client with the Standard Library

## Resilient HTTP Requests with `net/http`

Go's standard library `net/http.Client` handles connection pooling, TLS, HTTP/2, and timeouts cleanly without third-party dependencies. Always follow these four rules:

1. **Never rely on `http.DefaultClient`** in production — create an `&http.Client{Timeout: ...}` with an explicit timeout.
2. **Use `http.NewRequestWithContext`** so callers can cancel in-flight requests.
3. **Always `defer resp.Body.Close()`** after checking `err != nil`.
4. **Always check errors from `io.ReadAll(resp.Body)`.**

> **Go 1.27 Improvement:** Closing an HTTP/1 `Response.Body` now automatically drains small amounts of unread response data so the underlying TCP connection can be reused cleanly. And for unit testing HTTP clients/servers deterministically with virtual time, Go 1.27 adds `httptest.NewTestServer` compatible with `testing/synctest`.

## Your Task

1. Create a 5-second timeout context and `&http.Client{Timeout: 5 * time.Second}`.
2. Build a `GET` request to `https://go.dev` with `http.NewRequestWithContext`.
3. Execute it with `client.Do(req)`, defer `resp.Body.Close()`, read the body, and print the status and byte count.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Resilient HTTP Client with the Standard Library
// Use http.Client with explicit timeouts, request context, and proper response body closing.
// Note (Go 1.27): HTTP/1 Response.Body.Close now automatically drains small unread bodies
// to improve TCP connection reuse.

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
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://go.dev", nil)
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Received %d bytes\n", len(body))
}
```
<!-- solution:end -->

</details>
