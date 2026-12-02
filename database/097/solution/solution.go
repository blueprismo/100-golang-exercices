// Exercise: API Data Retrieval with Path Parameters (Fiber v3 + MongoDB v2)
// Reuse a single MongoDB client across requests and pass c.Context() to queries.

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
	name := c.Params("name")
	filter := bson.D{{Key: "name", Value: name}}

	var user User
	err := api.users.FindOne(c.Context(), filter).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(fiber.StatusNotFound).JSON(APIResponse{
			Status:  fiber.StatusNotFound,
			Message: "user not found",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(APIResponse{
			Status:  fiber.StatusInternalServerError,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(APIResponse{
		Status:  fiber.StatusOK,
		Message: "success",
		Data:    user,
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
