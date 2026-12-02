package main

import "testing"

func TestHello(t *testing.T) {
	t.Skip("TODO: remove t.Skip and verify HelloTest() returns \"Hello, Test\"")

	have := HelloTest()
	want := "Hello, Test"
	if have != want {
		t.Fatalf("HelloTest() = %q, want %q", have, want)
	}
}
