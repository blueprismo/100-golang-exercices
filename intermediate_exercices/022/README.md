# Exercise 22: Random Numbers (`math/rand/v2`)

## Modern Random Numbers in Go

Since Go 1.22, **`math/rand/v2`** is the standard package for pseudo-random number generation:

- **Automatically seeded** — no more `rand.Seed(time.Now().UnixNano())` (which was deprecated in Go 1.20).
- **Concurrency-safe** top-level functions (`rand.IntN`, `rand.Float64`, `rand.N`).
- **Cleaner naming** — `rand.IntN(n)` returns a value in `[0, n)`.
- **Go 1.27 addition:** `*rand.Rand` also supports the generic method `r.N(n)` matching the top-level `rand.N` function.

> **Security Note:** For cryptographic randomness (tokens, keys, passwords), always use `crypto/rand`, never `math/rand/v2`.

## Your Task

Write a program using `math/rand/v2` that simulates rolling a 6-sided die (returning values from `1` through `6`).

<!-- starter:start -->
```go
// Exercise: Random numbers (math/rand/v2)
// Create a program that mimics rolling a 6-sided die (values 1 through 6).
// Tip: Go 1.22+ provides "math/rand/v2" which is automatically seeded — no rand.Seed() needed!

package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// TODO: Roll a 6-sided die using rand.IntN and print the result.
	_ = rand.IntN
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
