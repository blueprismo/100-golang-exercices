# Exercise: Functions II

Functions can also return multiple values, like in this example:

```go
func convertCaps (name string) (string, string) {
  // convert a name to capital letters, and return the original and the transformed one
  transformed := strings.ToUpper(name)
  return name, transformed
}

name, upperName := convertCaps("john")
fmt.Printf("original: %v, transformed: %v", name, upperName) 
// Output: original: john, transformed: JOHN
```

Exercise:

- Create a function that returns 2 integer values
- The function will take 2 integers as input (int)
- The first returned value will be the sum of the arguments, and the second the substraction of them

<!-- starter:start -->
```go
// Exercise: Functions with multiple return values
// Implement operation(x, y int) (int, int) returning (x + y, x - y).

package main

import "fmt"

func operation(x, y int) (int, int) {
	// TODO: Return sum and difference of x and y.
	_, _ = x, y
	return 0, 0
}

func main() {
	sum, diff := operation(10, 5)
	fmt.Println(sum, diff)
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Functions with multiple return values
// Return both the sum and difference of two integers.

package main

import "fmt"

func operation(x, y int) (int, int) {
	return x + y, x - y
}

func main() {
	sum, diff := operation(10, 5)
	fmt.Println(sum, diff)
}
```
<!-- solution:end -->

</details>
