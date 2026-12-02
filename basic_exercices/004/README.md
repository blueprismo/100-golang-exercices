# Exercise: Two string variables

You can operate with strings. For instance we can build a quote by adding 2 string variables together:

```go
fmt.Println("My pet is called " + dog_name + ", and he loves" +  dog_favourite_food)
```

There are multiple [conventions](https://en.wikipedia.org/wiki/Naming_convention_(programming)#Go) for variable naming, like `thisVariable` (camelCase), `this_variable` (snake_case), `this-variable` (kebab-case)...

In golang, camelCase and UpperCamelCase are preferred; making the first letter uppercase exports that piece of code, while lowercase makes it only usable within the current scope.

Exercise: Concatenate two string variables and print it's result

- One variable should be called "helloWorld" and the other "itsMeMario"
- There should be a space between them

<!-- starter:start -->
```go
// Exercise: Concatenate two string variables and print the result.
// One variable should be called "helloWorld" and the other "itsMeMario".
// There should be a space between them.

package main

import "fmt"

func main() {
	var helloWorld, itsMeMario string
	// TODO: Assign values to helloWorld and itsMeMario, then concatenate and print them.
	fmt.Println(helloWorld, itsMeMario)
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
	helloWorld := "Hello World!"
	itsMeMario := "It's a me, Mario"
	fmt.Println(helloWorld + " " + itsMeMario)
}
```
<!-- solution:end -->

</details>
