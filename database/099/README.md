# Exercise 99: API Data Updates with `PUT`

## Updating Documents with `UpdateOne` and `$set`

Use MongoDB's `$set` operator with `UpdateOne` to update fields on a matching document, and check `res.MatchedCount == 0` to return `404 Not Found` when no user matched:

```go
filter := bson.D{{Key: "name", Value: c.Params("name")}}
update := bson.D{{
    Key: "$set",
    Value: bson.D{
        {Key: "name", Value: user.Name},
        {Key: "age", Value: user.Age},
    },
}}
res, err := api.users.UpdateOne(c.Context(), filter, update)
```

Test with `curl`:

```bash
curl -X PUT http://localhost:3000/user/Kyle \
  -H "Content-Type: application/json" \
  -d '{"name":"Kyle","age":24}'
```

## Your Task

Implement `(*UserAPI).updateUser` for `PUT /user/:name`.

<!-- starter:start -->
```go
// Exercise: API Data Updates with PUT (Fiber v3 + MongoDB v2)
// Implement PUT /user/:name using api.users.UpdateOne with a $set update document.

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
	filter := bson.D{{Key: "name", Value: c.Params("name")}}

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

func (api *UserAPI) createUser(c fiber.Ctx) error {
	var user User
	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "invalid user payload: " + err.Error(),
		})
	}

	res, err := api.users.InsertOne(c.Context(), user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(APIResponse{
			Status:  fiber.StatusInternalServerError,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(APIResponse{
		Status:  fiber.StatusCreated,
		Message: "created",
		Data:    res,
	})
}

func (api *UserAPI) updateUser(c fiber.Ctx) error {
	// TODO: Parse body into User, run api.users.UpdateOne with bson.M{"$set": update},
	// return 404 if MatchedCount == 0, and return 200 OK with the update result.
	return c.Status(fiber.StatusNotImplemented).JSON(APIResponse{
		Status:  fiber.StatusNotImplemented,
		Message: "TODO: implement updateUser",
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
	app.Post("/user", api.createUser)
	app.Put("/user/:name", api.updateUser)

	log.Fatal(app.Listen(":3000"))
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: API Data Updates with PUT (Fiber v3 + MongoDB v2)
// Update a matching user document via PUT /user/:name using UpdateOne.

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
	filter := bson.D{{Key: "name", Value: c.Params("name")}}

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

func (api *UserAPI) createUser(c fiber.Ctx) error {
	var user User
	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "invalid user payload: " + err.Error(),
		})
	}

	res, err := api.users.InsertOne(c.Context(), user)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(APIResponse{
			Status:  fiber.StatusInternalServerError,
			Message: err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(APIResponse{
		Status:  fiber.StatusCreated,
		Message: "created",
		Data:    res,
	})
}

func (api *UserAPI) updateUser(c fiber.Ctx) error {
	var user User
	if err := c.Bind().Body(&user); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(APIResponse{
			Status:  fiber.StatusBadRequest,
			Message: "invalid user payload: " + err.Error(),
		})
	}

	filter := bson.D{{Key: "name", Value: c.Params("name")}}
	update := bson.D{{
		Key: "$set",
		Value: bson.D{
			{Key: "name", Value: user.Name},
			{Key: "age", Value: user.Age},
		},
	}}

	res, err := api.users.UpdateOne(c.Context(), filter, update)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(APIResponse{
			Status:  fiber.StatusInternalServerError,
			Message: err.Error(),
		})
	}
	if res.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(APIResponse{
			Status:  fiber.StatusNotFound,
			Message: "user not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(APIResponse{
		Status:  fiber.StatusOK,
		Message: "updated",
		Data:    res,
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
	app.Post("/user", api.createUser)
	app.Put("/user/:name", api.updateUser)

	log.Fatal(app.Listen(":3000"))
}
```
<!-- solution:end -->

</details>
