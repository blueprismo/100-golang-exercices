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
