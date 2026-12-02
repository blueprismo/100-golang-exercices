// Exercise: Gin POST requests
// Implement postAlbums(c *gin.Context) to bind JSON from the request body,
// append the new album to albums, and respond with HTTP 201 Created.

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
	// TODO: Bind JSON with c.BindJSON(&newAlbum), append to albums, and return http.StatusCreated.
	_ = c
}

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.POST("/albums", postAlbums)

	if err := router.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}
