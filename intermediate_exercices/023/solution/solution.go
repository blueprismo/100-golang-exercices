// Exercise: Random numbers in a custom range (math/rand/v2)
// Generate a random integer in the inclusive range [-50, +50].

package main

import (
	"fmt"
	"math/rand/v2"
)

func randomInRange(minVal, maxVal int) int {
	return rand.IntN(maxVal-minVal+1) + minVal
}

func main() {
	randomNum := randomInRange(-50, 50)
	fmt.Printf("Random number: %d\n", randomNum)
}
