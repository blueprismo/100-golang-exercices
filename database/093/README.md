# Exercise 93: Document Queries and Unmarshaling

## Querying with `FindOne` and Keyed `bson.D`

Build ordered BSON filters with explicit `Key` and `Value` field names (required for clean `go vet`):

```go
filter := bson.D{{Key: "name", Value: "John"}}
var result User
err := usersCollection.FindOne(ctx, filter).Decode(&result)
```

## Your Task

1. Insert `User{Name: "Mary", Age: 50}` into `"users"`.
2. Query for `"John"` with `FindOne` and decode the result into a `User` struct.

<!-- starter:start -->
```go
// Exercise: Document Queries and Unmarshaling
// Insert a user ("Mary", 50), then query for a user named "John" with FindOne
// using a keyed bson.D filter and decode the result into a User struct.

package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type User struct {
	Name string `bson:"name"`
	Age  int    `bson:"age"`
}

func main() {
	_ = godotenv.Load()

	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		log.Fatal("MONGODB_URI environment variable is required")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	}()

	usersCollection := client.Database("TestCluster").Collection("users")

	// TODO: Insert User{Name: "Mary", Age: 50}, then FindOne with bson.D{{Key: "name", Value: "John"}} and Decode(&result).
	_, _ = usersCollection, bson.D{}
	log.Println("TODO: query and decode a user")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Document Queries and Unmarshaling
// Query MongoDB with FindOne and decode the BSON document into a Go struct.

package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type User struct {
	Name string `bson:"name"`
	Age  int    `bson:"age"`
}

func main() {
	_ = godotenv.Load()

	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		log.Fatal("MONGODB_URI environment variable is required")
	}

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			log.Printf("disconnect error: %v", err)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	usersCollection := client.Database("TestCluster").Collection("users")

	res, err := usersCollection.InsertOne(ctx, User{Name: "Mary", Age: 50})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Inserted user ID:", res.InsertedID)

	filter := bson.D{{Key: "name", Value: "John"}}
	var result User
	if err := usersCollection.FindOne(ctx, filter).Decode(&result); err != nil {
		log.Fatal(err)
	}
	log.Printf("Found user: %+v\n", result)
}
```
<!-- solution:end -->

</details>
