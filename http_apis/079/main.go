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
