package main

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Exercise: Fuzz Testing
// Seed FuzzHex with sample byte slices via f.Add(seed), then verify in f.Fuzz
// that hex.DecodeString(hex.EncodeToString(in)) always round-trips back to in.
// Run with: go test -fuzz=FuzzHex -fuzztime=5s
func FuzzHex(f *testing.F) {
	f.Skip("TODO: remove f.Skip, add seed inputs with f.Add, and implement the f.Fuzz target")
	_, _, _ = bytes.Equal, hex.EncodeToString, hex.DecodeString
}
