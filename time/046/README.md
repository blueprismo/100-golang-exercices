# Exercise 46: Time Basics and Formatting

## Go's Reference Time

Instead of format tokens like `YYYY-MM-DD`, Go formats dates by showing how a single memorable reference time would look:

```text
Mon Jan 2 15:04:05 MST 2006
(01/02 03:04:05PM '06 -0700)
```

Use `15:04:05` for 24-hour time (or the standard library constants `time.TimeOnly`, `time.DateOnly`, `time.DateTime`, and `time.RFC3339`).

## Your Task

1. Get the current UTC timestamp with `time.Now().UTC()`.
2. Format and print it as `2006 Jan 02`, `2006/Jan/02`, `time.TimeOnly` (`15:04:05`), and `time.DateTime`.

<!-- starter:start -->
```go
// Exercise: Time basics and formatting
// Get the current UTC time and format it as:
// - "2006 Jan 02"
// - "2006/Jan/02"
// - "15:04:05" (or time.TimeOnly)
//
// Go's reference time is: Mon Jan 2 15:04:05 MST 2006 (01/02 03:04:05PM '06 -0700).

package main

import (
	"fmt"
	"time"
)

func main() {
	// TODO: Get time.Now().UTC() and format it with the layouts above.
	_ = time.Now
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Time basics and formatting
// Go's reference time is: Mon Jan 2 15:04:05 MST 2006.

package main

import (
	"fmt"
	"time"
)

func main() {
	current := time.Now().UTC()

	fmt.Println("Date:", current.Format("2006 Jan 02"))
	fmt.Println("Date:", current.Format("2006/Jan/02"))
	fmt.Println("Time (24h):", current.Format(time.TimeOnly))
	fmt.Println("DateTime:", current.Format(time.DateTime))
}
```
<!-- solution:end -->

</details>
