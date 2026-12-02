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
