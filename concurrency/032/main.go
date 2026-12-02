// Exercise: Goroutines
// Start start() as a goroutine inside main().
// Notice how main() continues executing immediately without waiting for the goroutine.

package main

import (
	"fmt"
	"time"
)

func main() {
	// TODO: Launch start() in a goroutine using the "go" keyword.
	fmt.Println("Started")
	// TODO: Sleep briefly (e.g. 1 second) so the goroutine has time to run.
	_ = time.Second
	fmt.Println("Finished")
}

func start() {
	fmt.Println("In Goroutine")
}
