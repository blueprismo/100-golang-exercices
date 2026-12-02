package main

import "testing"

func TestHello(t *testing.T) {
	have := HelloTest()
	want := "Hello, Test"

	if have != want {
		t.Fatalf("HelloTest() = %q, want %q", have, want)
	}
	t.Log("Test passed!")
}
