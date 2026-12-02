# Exercise 82: Gin Query Parameters

## Query String Parameters

Query parameters are key-value pairs in the URL after the `?` symbol. They're used for filtering, pagination, and optional parameters.

## Query Parameter Examples

```
http://example.com/albums?artist=Beatles&year=1969
http://example.com/search?q=go+programming&limit=10
```

## Accessing Query Parameters in Gin

```go
r.GET("/albums", func(c *gin.Context) {
    artist := c.Query("artist")        // Required parameter
    year := c.DefaultQuery("year", "") // Optional with default
    
    if artist == "" {
        c.JSON(400, gin.H{"error": "artist parameter required"})
        return
    }
    
    // Use parameters to filter results
})
```

## Query Parameter Methods

- **c.Query("key")**: Get parameter value (empty string if not found)
- **c.DefaultQuery("key", "default")**: Get parameter with default value
- **c.GetQuery("key")**: Get parameter and boolean indicating if present

## Common Use Cases

- **Filtering**: `?category=electronics&price=100`
- **Pagination**: `?page=2&limit=20`
- **Search**: `?q=search+term`
- **Sorting**: `?sort=name&order=asc`

## Your Task

Create an endpoint that handles query parameters:
1. Accept query parameters (like artist name, year, etc.)
2. Use parameters to filter or search albums
3. Provide default values for optional parameters
4. Return filtered results based on query parameters
5. Handle missing required parameters gracefully

This demonstrates building flexible APIs that accept optional filtering criteria.

<!-- starter:start -->
```go
// Exercise: Gin query string parameters
// Update getAlbums so GET /albums?id=2 returns that specific album,
// while GET /albums (with no id query parameter) returns all albums.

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
	// TODO: Check c.Query("id"). If empty, return all albums; otherwise find and return the matching album (or 404).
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
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Gin query string parameters
// Support filtering albums via query string: GET /albums?id=2.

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
	id := c.Query("id")
	if id == "" {
		c.IndentedJSON(http.StatusOK, albums)
		return
	}

	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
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
