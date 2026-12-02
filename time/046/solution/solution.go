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
