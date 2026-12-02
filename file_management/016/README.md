# Exercise 16: Check if a File Exists

## Checking File Existence in Go

Use `os.Stat` together with `errors.Is(err, os.ErrNotExist)` to reliably distinguish between a missing file and other errors (such as permission errors):

```go
_, err := os.Stat("example.txt")
switch {
case err == nil:
    // file exists
case errors.Is(err, os.ErrNotExist):
    // file does not exist
default:
    // another error occurred (e.g. permission denied)
}
```

> **Go 1.24+ Tip:** When opening or checking user-supplied file paths inside a specific directory, consider `os.OpenRoot` (`*os.Root`) to prevent directory traversal attacks.

## Your Task

1. Call `os.Stat` on a file path.
2. Check whether `err == nil`, `errors.Is(err, os.ErrNotExist)`, or another error occurred.
3. Print the result clearly.

<!-- starter:start -->
```go
// Exercise: Check if a file exists
// Tip: use os.Stat and errors.Is(err, os.ErrNotExist).

package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	filename := "main.go"
	// TODO: Use os.Stat(filename) and errors.Is(err, os.ErrNotExist) to check if the file exists.
	_, _ = filename, errors.Is
	_ = os.ErrNotExist
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Check if a file exists
// Tip: use os.Stat and errors.Is(err, os.ErrNotExist).

package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	filename := "file-exists.go"

	_, err := os.Stat(filename)
	switch {
	case err == nil:
		fmt.Printf("File %q exists\n", filename)
	case errors.Is(err, os.ErrNotExist):
		fmt.Printf("File %q does not exist\n", filename)
	default:
		fmt.Printf("Could not check file %q: %v\n", filename, err)
	}
}
```
<!-- solution:end -->

</details>
