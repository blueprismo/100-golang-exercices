# Exercise 17: Read a File

## Reading Files with `os.ReadFile`

Go's `os.ReadFile` reads an entire file into a `[]byte` slice in a single call. (The older `io/ioutil.ReadFile` has been deprecated since Go 1.16.)

```go
data, err := os.ReadFile("read.txt")
if err != nil {
    log.Fatal(err)
}
fmt.Println(string(data))
```

## Your Task

1. Run from the `file_management/017` directory (which contains `read.txt`).
2. Read `read.txt` with `os.ReadFile`.
3. Handle any error with `log.Fatal` and print the file contents as a string.

<!-- starter:start -->
```go
// Exercise: Read a file
// Use os.ReadFile (which replaced the deprecated io/ioutil.ReadFile in Go 1.16)
// to read and print the contents of "read.txt".

package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	// TODO: Replace the path if needed and read "read.txt" with os.ReadFile.
	_ = log.Fatal
	_ = os.ReadFile
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Read a file
// Run from file_management/017 (or pass a path) so "read.txt" can be found.

package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	data, err := os.ReadFile("read.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
}
```
<!-- solution:end -->

</details>
