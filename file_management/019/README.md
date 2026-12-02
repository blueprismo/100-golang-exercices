# Exercise: Rename a file

This exercise is a simple one, you deserve it!
the "os" package also has a function to [rename](https://pkg.go.dev/os#Rename) a file (as long as you have permissions for it, and that the file exists)

The `os.Rename` function signature:

```go
func Rename(oldpath, newpath string) error
```

Exercise: Rename an existing file from an old name to a new name.

<!-- starter:start -->
```go
// Exercise: Rename a file from name1.txt to name2.txt
// Tip: use os.Rename from the "os" package.

package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	src := "name1.txt"
	dest := "name2.txt"
	// TODO: Rename src to dest using os.Rename and handle any error.
	_, _ = src, dest
	_ = log.Fatal
	_ = os.Rename
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Rename a file from name1.txt to name2.txt
// Tip: use os.Rename from the "os" package.

package main

import (
	"log"
	"os"
)

func main() {
	src := "name1.txt"
	dest := "name2.txt"

	if err := os.Rename(src, dest); err != nil {
		log.Fatal(err)
	}
}
```
<!-- solution:end -->

</details>
