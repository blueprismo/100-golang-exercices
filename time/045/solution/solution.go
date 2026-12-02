// Exercise: Tickers
// Use time.NewTicker with defer ticker.Stop() and a done channel for clean shutdown.
// Note (Go 1.23+/1.27): Ticker channels are synchronous (unbuffered) and garbage-collected when unreferenced.

package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	done := time.After(5 * time.Second)

	for {
		select {
		case <-done:
			fmt.Println("Done!")
			return
		case t := <-ticker.C:
			fmt.Println("Tick at", t.Format(time.TimeOnly))
		}
	}
}
