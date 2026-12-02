package main

import "testing"

func TestHello(t *testing.T) {
	have := HelloTest()
	want := "Hello, Test"

	// Use t.Fatalf when subsequent lines in the test should not execute on failure.
	if have != want {
		t.Fatalf("HelloTest() = %q, want %q", have, want)
	}
	t.Log("Test passed!")
}
