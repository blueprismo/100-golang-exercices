package main

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Run with: go test -fuzz=FuzzHex -fuzztime=5s
func FuzzHex(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {9}, {0xa}, {0xf}, {1, 2, 3, 4}} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, in []byte) {
		enc := hex.EncodeToString(in)
		out, err := hex.DecodeString(enc)
		if err != nil {
			t.Fatalf("%x: decode failed: %v", in, err)
		}
		if !bytes.Equal(in, out) {
			t.Fatalf("%x: not equal after round trip: %x", in, out)
		}
	})
}
