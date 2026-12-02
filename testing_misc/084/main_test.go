package main

import "testing"

func TestHello(t *testing.T) {
	t.Skip("TODO: remove t.Skip, run `go test -v` to see it fail, then fix HelloTest()")

	have := HelloTest()
	want := "Hello, Test"

	if have != want {
		t.Fatalf("HelloTest() = %q, want %q", have, want)
	}
	t.Log("Test passed!")
}
