// Exercise: Time comparison and operations
// Compare two time.Time values using Sub, Equal, and After.

package main

import (
	"fmt"
	"time"
)

func main() {
	start := time.Date(2020, 2, 1, 3, 0, 0, 0, time.UTC)
	end := time.Date(2021, 2, 1, 12, 0, 0, 0, time.UTC)

	difference := end.Sub(start)
	fmt.Printf("The difference is: %v\n", difference)

	if start.Equal(end) {
		fmt.Println("They are equal")
	} else {
		fmt.Println("They are NOT equal")
	}

	fmt.Printf("It is %t that the start date comes after the end date\n", start.After(end))
}
