// Exercise: Time arithmetic
// Add 20 minutes to the current UTC time and print both timestamps.

package main

import (
	"fmt"
	"time"
)

func main() {
	current := time.Now().UTC()
	// TODO: Add 20 minutes to current using current.Add(20 * time.Minute).
	fmt.Println("Now:", current)
}
