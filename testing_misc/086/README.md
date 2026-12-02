# Exercise 86: Benchmark Testing (`for b.Loop()`)

## Modern Go Benchmarking (Go 1.24+)

Since Go 1.24, **`for b.Loop()`** is the preferred way to write benchmarks instead of the older `for i := 0; i < b.N; i++`:

```go
func BenchmarkRandInt(b *testing.B) {
    for b.Loop() {
        rand.Int()
    }
}
```

Why `b.Loop()` is better:
- Expensive setup before the loop and cleanup after the loop run **once** instead of per iteration count ramp-up, with timers managed automatically.
- The compiler will not optimize away calls inside `b.Loop()`.

Run benchmarks with:

```bash
go test -bench=. -benchmem ./testing_misc/086/solution
```

## Your Task

Implement `BenchmarkRandInt` using `for b.Loop()` and `math/rand/v2`'s `rand.Int()`.

<!-- starter:start -->
```go
package main

import (
	"math/rand/v2"
	"testing"
)

// Exercise: Benchmark Testing
// Write BenchmarkRandInt(b *testing.B) using Go 1.24+'s `for b.Loop()` idiom
// to benchmark rand.Int() from math/rand/v2.
// Run with: go test -bench=. -benchmem
func BenchmarkRandInt(b *testing.B) {
	// TODO: Replace this with `for b.Loop() { rand.Int() }`.
	_ = rand.Int
	_ = b
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
package main

import (
	"math/rand/v2"
	"testing"
)

// BenchmarkRandInt uses Go 1.24+'s b.Loop(), which handles timer reset automatically
// and prevents the compiler from optimizing away the benchmarked call.
// Run with: go test -bench=. -benchmem
func BenchmarkRandInt(b *testing.B) {
	for b.Loop() {
		rand.Int()
	}
}
```
<!-- solution:end -->

</details>
