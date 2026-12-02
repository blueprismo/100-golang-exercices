# Exercise: Comments

Comments in code are for explanatory purposes, if some other programmer is working with our code we can give a briefly explanation about what our code does. The comments are ignored by the compiler, it's only useful for the other humans to better understand the code.

## There are two types of comments in golang

### Inline comments

They only comment a single line, in order to comment a line in go, the double slash `//` is added at the beginning of the line.

### Multi-line comments or block comments

They comment multiple lines, they use the `/* <COMMENT> */` syntax.

- Use the fmt package

Exercise: Create a program that shows your name, address and also has some comments in it

<!-- starter:start -->
```go
// Exercise: Create a program that prints your name and address and includes comments explaining each step.
// - Use the "fmt" package

package main

func main() {
	// TODO: Import "fmt" and print your name and address with descriptive comments.
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
package main

import "fmt"

func main() {
	// Print my name.
	fmt.Println("My name is Enin")
	// Print my address.
	fmt.Println("My address is: Summoner's Rift 42")
}
```
<!-- solution:end -->

</details>
