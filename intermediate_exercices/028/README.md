# Exercise: Functions inception

A function is a block of statements that can be used repeatedly in a program.

Functions are very convenient and widely used in programming, making it easier to read, understand, and maintain. They also promote code reuse [DRY principle](https://en.wikipedia.org/wiki/Don%27t_repeat_yourself)

## The anatomy of a function

```go
func functionName(param1 type1, param2 type2) returnType { // This is called the function signature
    // Inside the braces we have the function body, where our function logic resides.
}
```

Example:

```go
func subtract(x,y int) int { // function signature
    return x - y // function body, will return to the function caller the operation of substracting x - y.
}

func main() {
    result := subtract(5,4) // the function is called and it's return value assigned to the `result` variable
    fmt.Println(result) // the result will be 1
}
```

Create a function that sums 2 numbers, then call that function from another function that sums another number.

<!-- starter:start -->
```go
// Exercise: Functions
// Implement sum(x, y) to add two integers, and secondSum(x, y, z) to call sum(x, y) and add z.
// In main, call only secondSum and print the result.

package main

import "fmt"

func sum(x, y int) int {
	// TODO: Return x + y.
	_, _ = x, y
	return 0
}

func secondSum(x, y, z int) int {
	// TODO: Call sum(x, y) and add z.
	_, _, _ = x, y, z
	return 0
}

func main() {
	result := secondSum(2, 3, 5)
	fmt.Println(result)
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Functions
// Implement sum(x, y) and call it from secondSum(x, y, z).

package main

import "fmt"

func sum(x, y int) int {
	return x + y
}

func secondSum(x, y, z int) int {
	return sum(x, y) + z
}

func main() {
	result := secondSum(2, 3, 5)
	fmt.Println(result)
}
```
<!-- solution:end -->

</details>
