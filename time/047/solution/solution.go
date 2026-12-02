// Exercise: Time arithmetic
// Add 20 minutes to the current UTC time.

package main

import (
	"fmt"
	"time"
)

func main() {
	current := time.Now().UTC()
	inTwentyMinutes := current.Add(20 * time.Minute)

	fmt.Println("Now:            ", current.Format(time.RFC3339))
	fmt.Println("In 20 minutes:  ", inTwentyMinutes.Format(time.RFC3339))
}
