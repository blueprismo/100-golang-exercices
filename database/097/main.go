// Exercise: API Data Retrieval with Path Parameters (Fiber v3 + MongoDB v2)
// Implement GET /user/:name on UserAPI to fetch a user by name from MongoDB.
// Return 404 Not Found if mongo.ErrNoDocuments, 500 on unexpected errors, and 200 OK with the user.

package main

import (
	"context"
	"errors"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type User struct {
	Name string `json:"name" bson:"name"`
	Age  int    `json:"age" bson:"age"`
}

type APIResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitzero"`
}

type UserAPI struct {
	users *mongo.Collection
}

func (api *UserAPI) helloWorld(c fiber.Ctx) error {
	return c.SendString("Hello, World!")
}

func (api *UserAPI) getUser(c fiber.Ctx) error {
	// TODO: Read c.Params("name"), query api.users.FindOne(c.Context(), bson.D{{Key: "name", Value: name}}),
	// handle mongo.ErrNoDocuments with fiber.StatusNotFound, and return the decoded User as JSON.
	_, _, _ = errors.Is, mongo.ErrNoDocuments, bson.D{}
	return c.Status(fiber.StatusNotImplemented).JSON(APIResponse{
		Status:  fiber.StatusNotImplemented,
		Message: "TODO: implement getUser",
	})
}

func connectDB() (*mongo.Client, *mongo.Collection) {
	_ = godotenv.Load()
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		log.Fatal("MONGODB_URI environment variable is required")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}
	return client, client.Database("TestCluster").Collection("users")
}

func main() {
	client, users := connectDB()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	}()

	api := &UserAPI{users: users}
	app := fiber.New()
	app.Get("/", api.helloWorld)
	app.Get("/user/:name", api.getUser)

	log.Fatal(app.Listen(":3000"))
}
