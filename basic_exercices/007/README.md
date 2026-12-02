# Exercise: Arrays II

A string variable is an array of tinier elements of type `char`.

For example the word `TREE` is an array of 4 characters, each character will have an assigned index.
The first element (with index 0) is the letter 'T', the second one (with index 1) is the letter 'R' and so on.

```txt
T - R - E - E
0 - 1 - 2 - 3
```

Exercise: With a single string variable named helloWorld, print only the first character.

- string[n] is how you should access the value, with n being the index number.

<!-- starter:start -->
```go
// Exercise: Accessing bytes in a string by index
// Access and print the first byte (ASCII value) of a string using string[0].
// Note: indexing a Go string accesses raw bytes (safe for ASCII; use runes for multi-byte UTF-8).

package main

import "fmt"

func main() {
	helloWorld := "Hello World!"
	// TODO: Print the first byte (and optionally character) of helloWorld.
	_ = helloWorld
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Accessing bytes in a string by index

package main

import "fmt"

func main() {
	helloWorld := "Hello World!"
	// Prints the ASCII byte value (72 for 'H').
	fmt.Println(helloWorld[0])
	// Prints the character representation ('H').
	fmt.Printf("%c\n", helloWorld[0])
}
```
<!-- solution:end -->

</details>
