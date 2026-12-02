# Exercise 85: Table-Driven Tests

## Table-Driven Subtests (`t.Run`)

Table-driven tests are one of Go's most beloved idioms. Combining a slice of test cases with `t.Run(tc.name, ...)` gives you clear per-case output and lets you run a single case with `go test -run TestReverse/unicode`.

Also notice `Reverse` uses `slices.Reverse([]rune(s))` (Go 1.21+) so multi-byte UTF-8 characters like emojis reverse cleanly instead of corrupting bytes!

## Your Task

Populate the `testcases` slice in `main_test.go` with at least 3 cases (including ASCII, spaces, and Unicode) and run `go test -v`.

<!-- starter:start -->
**`main.go`**

```go
// Exercise: Table-Driven Tests
// Write table-driven subtests in main_test.go for the UTF-8-safe Reverse function below.

package main

import (
	"fmt"
	"slices"
)

func Reverse(s string) string {
	runes := []rune(s)
	slices.Reverse(runes)
	return string(runes)
}

func main() {
	input := "The quick brown fox jumped over the lazy dog"
	rev := Reverse(input)
	doubleRev := Reverse(rev)
	fmt.Printf("original:       %q\n", input)
	fmt.Printf("reversed:       %q\n", rev)
	fmt.Printf("reversed again: %q\n", doubleRev)
}
```

**`main_test.go`**

```go
package main

import "testing"

func TestReverse(t *testing.T) {
	testcases := []struct {
		name string
		in   string
		want string
	}{
		// TODO: Add at least 3 test cases (including ASCII, spaces, and Unicode).
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := Reverse(tc.in)
			if got != tc.want {
				t.Errorf("Reverse(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
**`solution.go`**

```go
// Exercise: Table-Driven Tests
// Reverse reverses a UTF-8 string safely using slices.Reverse on []rune.

package main

import (
	"fmt"
	"slices"
)

func Reverse(s string) string {
	runes := []rune(s)
	slices.Reverse(runes)
	return string(runes)
}

func main() {
	input := "The quick brown fox jumped over the lazy dog"
	rev := Reverse(input)
	doubleRev := Reverse(rev)
	fmt.Printf("original:       %q\n", input)
	fmt.Printf("reversed:       %q\n", rev)
	fmt.Printf("reversed again: %q\n", doubleRev)
}
```

**`reverse_test.go`**

```go
package main

import "testing"

func TestReverse(t *testing.T) {
	testcases := []struct {
		name string
		in   string
		want string
	}{
		{name: "ascii", in: "Hello, world", want: "dlrow ,olleH"},
		{name: "single space", in: " ", want: " "},
		{name: "punctuation and digits", in: "!12345", want: "54321!"},
		{name: "unicode", in: "Go 🚀", want: "🚀 oG"},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := Reverse(tc.in)
			if got != tc.want {
				t.Errorf("Reverse(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
```
<!-- solution:end -->

</details>
