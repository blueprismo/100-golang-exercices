# Exercise: while loop

While in other programs there is a "while" loop, for instance python, in go there is no such a keyword!
The idiomatic equivalent in golang is a simplified for loop where you put the condition.

Bear in mind, that this can create infinite loops if the logic inside the loop is not properly handled. That is, the condition that is being checked must change towards exiting the loop.

A simple example of this loop that prints the numbers from 0 to 100

```go
init := 0
end := 100
for (init <= end) {
  fmt.Println(init)
  init++
  }
```

Exercise: With a simple "for" loop, print the numbers from 30 to 50

<!-- starter:start -->
```go
// Exercise: While-style for loop
// Go has no "while" keyword — use a condition-only for loop instead.
// Print the numbers from 30 to 50 (inclusive).

package main

import "fmt"

func main() {
	current := 30
	end := 50
	// TODO: Loop while current <= end, printing and incrementing current.
	_, _ = current, end
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: While-style for loop
// Go has no "while" keyword — use a condition-only for loop instead.
// Print the numbers from 30 to 50 (inclusive).

package main

import "fmt"

func main() {
	current := 30
	end := 50

	for current <= end {
		fmt.Println(current)
		current++
	}
}
```
<!-- solution:end -->

</details>
