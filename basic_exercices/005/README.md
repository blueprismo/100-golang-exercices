# Exercise: Format Verbs

Go provides an easy way to format verbs into your output. This is called formatting verbs.
You tell the program how do you want the variable to be expressed, according to it's variable type.

The formatting verb acts like a placeholder for the variable that you pass into it, here are two examples

The verb `%v` prints the value in it's default format

```go
fmt.Printf("my string variable contains %v", dog_name)
```

Will print "my string variable contains Scooby"

The verb `%T` prints the variable type

```go
fmt.Printf("my string variable is of type %T", dog_name)
```

Will print "my string variable is of type string"

You can check all the format verbs in the documentation: https://pkg.go.dev/fmt#hdr-Printing

Exercise: Print some verbs with their corresponding letter

- Format verbs are followed by a '%' character.

<!-- starter:start -->
```go
// Exercise: Format verbs
// Print the variables below using fmt.Printf with the appropriate format verbs.
// Example: fmt.Printf("Hello, my name is %s\n", name)
// Reference: https://pkg.go.dev/fmt#hdr-Printing

package main

import "fmt"

func main() {
	name := "Anna"
	age := int64(20)
	legal := true
	weight := float32(70.12)

	// TODO: Print name (%s), age (%d), legal (%t), and weight (%.2f) with fmt.Printf.
	_, _, _, _ = name, age, legal, weight
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Format verbs
// Reference: https://pkg.go.dev/fmt#hdr-Printing

package main

import "fmt"

func main() {
	name := "Anna"
	age := int64(20)
	legal := true
	weight := float32(70.12)

	fmt.Printf(
		"My name is %s, I am %d years old, it is %t that I can drive a car, and my pet weighs %.2f kilograms.\n",
		name, age, legal, weight,
	)
}
```
<!-- solution:end -->

</details>
