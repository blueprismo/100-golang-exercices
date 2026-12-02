# Exercise: Recap

This is the final exercise from the basic_exercises block. You will put in practice what you've learned.

In this exercise, we are going to check wether the user has entered a number and if the number is even.

An even number is the one that is divisible by 2 with no remainder.
In order to get the remainder from a division, there is the [remainder/modulo operator](https://en.wikipedia.org/wiki/Modulo) `%`.

For simplicity, we are not going to check if the input is a number or not, we are assuming always a number is entered.

- Define an `int32` variable called `number`
- Create a function to check if a number is even, the function will be called `isEven`
- The function will print to the standard output if the number is even or odd.
- That function will return a `bool` value.

<!-- starter:start -->
```go
// Exercise: Recap (User input, functions, and conditionals)
// Read a number from the console and check whether it is even or odd.

package main

import "fmt"

func main() {
	// TODO: Read an integer from standard input and print whether it is even or odd.
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Recap (User input, functions, and conditionals)
// Read a number from the console and check whether it is even or odd.

package main

import "fmt"

func main() {
	var number int
	fmt.Print("Enter a number: ")
	if _, err := fmt.Scanln(&number); err != nil {
		fmt.Println("Invalid number:", err)
		return
	}

	if isEven(number) {
		fmt.Println("It is even")
	} else {
		fmt.Println("It is odd")
	}
}

func isEven(number int) bool {
	return number%2 == 0
}
```
<!-- solution:end -->

</details>
