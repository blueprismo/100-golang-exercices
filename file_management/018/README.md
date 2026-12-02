# Exercise 18: Write to a File

## Writing Files with `os.WriteFile`

For straightforward writes, `os.WriteFile(name, data, perm)` creates or truncates the file, writes all bytes, and closes it automatically:

```go
if err := os.WriteFile("countries.txt", []byte("Germany\nFrance\n"), 0o644); err != nil {
    log.Fatal(err)
}
```

Use `os.Create` (with `defer file.Close()`) when streaming large amounts of data incrementally.

## Your Task

Write a list of 5 countries (one per line) to `countries.txt` and check for errors.

<!-- starter:start -->
```go
// Exercise: Write a list of 5 countries to a file
// Tip: use os.WriteFile or os.Create from the "os" package.

package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	// TODO: Write 5 country names (one per line) to "countries.txt".
	_ = log.Fatal
	_ = os.WriteFile
	fmt.Println("TODO")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Write a list of 5 countries to a file
// Tip: use os.WriteFile for simple writes, or os.Create for streaming writes.

package main

import (
	"log"
	"os"
)

func main() {
	content := "Germany\nFrance\nUSA\nSpain\nUK\n"

	if err := os.WriteFile("countries.txt", []byte(content), 0o644); err != nil {
		log.Fatal(err)
	}
}
```
<!-- solution:end -->

</details>
