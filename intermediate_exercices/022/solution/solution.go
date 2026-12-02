// Exercise: Random numbers (math/rand/v2)
// Mimic rolling a 6-sided die (values 1 through 6).

package main

import (
	"fmt"
	"math/rand/v2"
)

func rollDice(sides int) int {
	// rand.IntN(n) returns a random int in [0, n).
	return rand.IntN(sides) + 1
}

func main() {
	fmt.Printf("Rolled dice: %d\n", rollDice(6))
}
