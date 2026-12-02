// Exercise: Time comparison and operations
// Given start and end times:
// 1. Compute the duration between them with end.Sub(start).
// 2. Check if they are equal with start.Equal(end).
// 3. Check if start comes after end with start.After(end).

package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Date(2020, 2, 1, 3, 0, 0, 0, time.UTC)
	end := time.Date(2021, 2, 1, 12, 0, 0, 0, time.UTC)

	// TODO: Compute Sub, Equal, and After and print the results.
	_, _ = start, end
	fmt.Println("TODO")
}
