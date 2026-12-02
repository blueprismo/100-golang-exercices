# Exercise 84: Understanding Test Failures

## `t.Errorf` vs. `t.Fatalf`

Go's `testing.T` provides two main ways to fail a test:

- `t.Errorf(...)` marks the test as failed **and continues executing** the rest of the test function.
- `t.Fatalf(...)` marks the test as failed **and stops executing** that test immediately.

Using `t.Fatalf` before `t.Log("Test passed!")` ensures the success log never prints when an assertion fails.

## Your Task

1. Remove `t.Skip(...)` from `main_test.go` and run `go test -v` to see a failing test report.
2. Fix `HelloTest()` in `main.go` so it returns `"Hello, Test"`, then re-run `go test -v` to see it pass.

<!-- starter:start -->
**`main.go`**

```go
// Exercise: Understanding Test Failures
// HelloTest currently returns the wrong greeting.
// 1. Remove t.Skip in main_test.go and run `go test -v` to observe a test failure.
// 2. Notice the difference between t.Errorf (records failure and continues) and t.Fatalf (stops immediately).
// 3. Fix HelloTest so the test passes!

package main

import "fmt"

func HelloTest() string {
	return "Hello, Test. THIS WILL FAIL"
}

func main() {
	fmt.Println(HelloTest())
}
```

**`main_test.go`**

```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
**`solution.go`**

```go
// Exercise: Understanding Test Failures
// After observing a failing test output, fixing the implementation makes `go test` pass.

package main

import "fmt"

func HelloTest() string {
	return "Hello, Test"
}

func main() {
	fmt.Println(HelloTest())
}
```

**`solution_test.go`**

```go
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
```
<!-- solution:end -->

</details>
