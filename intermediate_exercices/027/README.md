# Exercise 27: Slices II

## Slicing Ranges (`slice[start:end]`)

Go slice expressions `slice[start:end]` are **half-open**:

- `start` is **inclusive** (0-based index).
- `end` is **exclusive**.
- The resulting length is `end - start`.

For `numbers := []int32{0, 1, 2, 3, 4}`, the middle 3 elements (`1, 2, 3`) sit at indices `1`, `2`, and `3`, so the expression is `numbers[1:4]`.

## Your Task

Extract the middle 3 elements from `numbers` using slice syntax and print the new slice along with its type (`%T`).

<!-- starter:start -->
```go
// Exercise: Slices II
// From the slice below, create a new slice containing only the middle 3 elements (1, 2, 3).
// Hint: use slice[start:end] syntax (start is inclusive, end is exclusive).

package main

import "fmt"

func main() {
	numbers := []int32{0, 1, 2, 3, 4}
	// TODO: Slice the middle 3 elements and print the slice and its type.
	_ = numbers
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Slices II
// From the slice below, create a new slice containing only the middle 3 elements (1, 2, 3).

package main

import "fmt"

func main() {
	numbers := []int32{0, 1, 2, 3, 4}
	middle := numbers[1:4]
	fmt.Printf("middle: %v, type: %T\n", middle, middle)
}
```
<!-- solution:end -->

</details>
