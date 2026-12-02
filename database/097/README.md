# Exercise 97: API Data Retrieval with Parameters (`GET`)

## Sharing a MongoDB Client & Reading Path Parameters

**Important architecture pattern:** Connect to MongoDB **once** at startup and inject the `*mongo.Collection` into your API handler struct (`UserAPI`). Never create a new `mongo.Connect` inside every HTTP handler (that leaks connections!).

Use `c.Params("name")` to read URL path parameters, pass `c.Context()` to MongoDB, and check `errors.Is(err, mongo.ErrNoDocuments)` to return HTTP `404 Not Found`.

## Your Task

Implement `(*UserAPI).getUser` for `GET /user/:name`:
1. Extract `c.Params("name")`.
2. Query MongoDB with `FindOne(c.Context(), bson.D{{Key: "name", Value: name}})`.
3. Return `404` if not found, `500` on unexpected errors, or `200` with the user JSON.

<!-- starter:start -->
```go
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
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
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
```
<!-- solution:end -->

</details>
