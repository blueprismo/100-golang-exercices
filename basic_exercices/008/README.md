# Exercise: Arrays III

Arrays are FIXED in size, meaning that they cannot grow bigger than it's original value. This also implies that operations with arrays should be done carefully as we may hit out of bounds errors. Dynamically sized arrays are called slices, which we will learn from them soon.

There is no need to initialize all the elements from an array, but remember that the remaining elements will contain it's zero value

Exercise: Create an array of 5 strings, and initialize it's 2 first values with some random strings.

<!-- starter:start -->
```go
// Exercise: Arrays II
// Create an array of 5 strings and initialize its first 2 elements with names.
// Print all 5 elements to see the zero values of the remaining slots.

package main

import "fmt"

func main() {
	// TODO: Declare [5]string with 2 initial names and print all elements.
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Arrays II
// Create an array of 5 strings and initialize its first 2 elements with names.

package main

import "fmt"

func main() {
	arr := [5]string{"Thomas", "Phillip"}

	for i, name := range arr {
		fmt.Printf("[%d] %q\n", i, name)
	}
}
```
<!-- solution:end -->

</details>
