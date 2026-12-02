# Exercise 81: Gin Path Parameters

## URL Path Parameters

Path parameters allow you to capture parts of the URL as variables. This is essential for REST APIs where you need to identify specific resources.

## Path Parameter Syntax

```go
// Route with parameter
r.GET("/albums/:id", getAlbumByID)

// In handler function
func getAlbumByID(c *gin.Context) {
    id := c.Param("id")  // Get the :id parameter
    // Use id to find specific album
}
```

## REST API Patterns

Common RESTful URL patterns:
- **GET /albums**: Get all albums
- **GET /albums/:id**: Get specific album
- **POST /albums**: Create new album
- **PUT /albums/:id**: Update specific album
- **DELETE /albums/:id**: Delete specific album

## Finding Resources

Typically you'd search a database or slice:
```go
func findAlbumByID(id string) (*Album, bool) {
    for _, album := range albums {
        if album.ID == id {
            return &album, true
        }
    }
    return nil, false
}
```

## HTTP Status Codes

- **200**: Found and returning resource
- **404**: Resource not found

## Your Task

Create a GET endpoint that:
1. Accepts an ID as a path parameter (`/albums/:id`)
2. Searches for an album with that ID
3. Returns the album if found (200 status)
4. Returns 404 error if not found
5. Uses proper REST conventions

This demonstrates building resource-specific API endpoints.

<!-- starter:start -->
```go
// Exercise: Gin path parameters
// Implement getAlbumByID(c *gin.Context) for GET /albums/:id.
// Extract the id via c.Param("id"), search albums, and return 200 OK or 404 Not Found.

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

func postAlbums(c *gin.Context) {
	var newAlbum album
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func getAlbumByID(c *gin.Context) {
	// TODO: Read c.Param("id"), find the matching album, or return 404 Not Found.
	_ = c
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.POST("/albums", postAlbums)
	// TODO: Register router.GET("/albums/:id", getAlbumByID).
	_ = getAlbumByID

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Gin path parameters
// Fetch a specific album by its path parameter at GET /albums/:id.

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

func postAlbums(c *gin.Context) {
	var newAlbum album
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func getAlbumByID(c *gin.Context) {
	id := c.Param("id")
	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.POST("/albums", postAlbums)
	router.GET("/albums/:id", getAlbumByID)

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}
```
<!-- solution:end -->

</details>
