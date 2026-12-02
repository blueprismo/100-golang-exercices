# Exercise 23: Random Numbers in a Range

## Generating Random Numbers in `[min, max]`

With `math/rand/v2`, you can shift and scale `rand.IntN` to generate an integer in any inclusive range `[minVal, maxVal]`:

```go
func randomInRange(minVal, maxVal int) int {
    return rand.IntN(maxVal-minVal+1) + minVal
}
```

Because `rand.IntN(101)` produces integers in `[0, 100]`, adding `-50` shifts the range cleanly to `[-50, +50]`.

## Your Task

Generate and print a random integer in the inclusive range `[-50, +50]` using `math/rand/v2`.

<!-- starter:start -->
```go
// Exercise: Random numbers in a custom range (math/rand/v2)
// Generate a random integer in the inclusive range [-50, +50].
// Tip: math/rand/v2 is auto-seeded and safe for concurrent use.

package main

import (
	"fmt"
	"math/rand/v2"
)

func main() {
	// TODO: Generate and print a random integer between -50 and +50 (inclusive).
	_ = rand.IntN
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
