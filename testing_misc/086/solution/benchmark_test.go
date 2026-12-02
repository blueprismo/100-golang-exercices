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
