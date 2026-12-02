# Exercise: Functions IV

Recursive functions are functions that call themselves.
An example of recursivity are fractals, or the "Linux" word meaning "Linux Is Not UniX".

A recursive function will always find a base case, which is the condition that will stop the function.

The function calls itself, creating a chain of calls. Each call solves a smaller part of the problem. When the base case is reached, the function starts returning the results back up the chain of calls, until the original problem is solved.

To put an example, the factorial of a number, is the number multiplied by n-1 until it reaches the base case, which always is `factorial(0) = 1`

```go
func factorial(n int) int {
  if n == 0 { // base case
    return 1
  } else {
    return n * factorial(n-1) // function calling itself with the argument decreasing.
  }
}
```

As we can see, the function calls itself but with the argument decreasing at every function call. This will drive our function argument closer to the base case after each call. The call stack would look like this:

![recursive case reaching base case](recursive.png)

Exercise:

Create a recursive function that returns the sequence of fibonacci up until the nth number

<!-- starter:start -->
```go
// Exercise: Recursion
// Implement a recursive function fibonacci(n int) int returning the nth Fibonacci number.

package main

import "fmt"

func fibonacci(n int) int {
	// TODO: Implement the base cases (n <= 1) and recursive step.
	_ = n
	return 0
}

func main() {
	fmt.Println(fibonacci(9))
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Recursion
// Return the nth Fibonacci number using recursion.

package main

import "fmt"

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

func main() {
	fmt.Println(fibonacci(9))
}
```
<!-- solution:end -->

</details>
