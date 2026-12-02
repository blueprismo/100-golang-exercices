# Exercise 79: Introduction to Gin Framework

## What is Gin?

Gin is a popular HTTP web framework for Go. It provides a more convenient API than the standard `net/http` package, with features like middleware, JSON binding, and easier routing.

## Why Use Gin?

- **Faster development**: Less boilerplate code
- **Built-in features**: JSON binding, validation, middleware
- **Performance**: Very fast HTTP router
- **Familiar API**: Similar to Express.js (Node.js)

## Installing Gin

```bash
go mod init your-project
go get -u github.com/gin-gonic/gin
```

## Basic Gin Server

```go
import "github.com/gin-gonic/gin"

func main() {
    r := gin.Default()
    
    r.GET("/", func(c *gin.Context) {
        c.JSON(200, gin.H{
            "message": "Hello World",
        })
    })
    
    r.Run(":8080")
}
```

## Gin vs net/http

**Standard net/http**:
```go
func handler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(data)
}
```

**With Gin**:
```go
func handler(c *gin.Context) {
    c.JSON(200, data)
}
```

## Your Task

Create your first Gin web server:
1. Install Gin framework
2. Create a basic server with Gin
3. Set up a simple route that returns JSON
4. Compare the simplicity to standard net/http

This introduces modern Go web development with frameworks.

<!-- starter:start -->
```go
// Exercise: Introduction to the Gin framework
// Create a Gin router with gin.Default(), implement getAlbums(c *gin.Context),
// register GET /albums, and run the server on localhost:8080.

package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

func getAlbums(c *gin.Context) {
	// TODO: Return albums with HTTP 200 using c.IndentedJSON(http.StatusOK, albums).
	_, _, _ = c, http.StatusOK, albums
}

func main() {
	router := gin.Default()
	// TODO: Register router.GET("/albums", getAlbums) and call router.Run("localhost:8080").
	_, _, _ = router, getAlbums, log.Fatal
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Introduction to the Gin framework
// Serve a JSON list of albums at GET /albums.

package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}
```
<!-- solution:end -->

</details>
