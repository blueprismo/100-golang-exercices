# Exercise 94: Bulk Insert Operations

## Inserting Multiple Documents with `InsertMany`

In **MongoDB Go Driver v2**, `InsertMany` accepts a typed slice like `[]User` directly — no need to wrap values in `[]any`:

```go
users := []User{
    {Name: "Edward", Age: 10},
    {Name: "Rose", Age: 30},
}
res, err := usersCollection.InsertMany(ctx, users)
```

## Your Task

1. Build a `[]User` slice of 5 users (including `"Rose"`).
2. Insert them in one round-trip with `InsertMany`.
3. Query `"Rose"` back using `FindOne`.

<!-- starter:start -->
```go
// Exercise: Bulk Insert Operations
// Insert at least 5 users in a single call using InsertMany (including one named "Rose"),
// then query for "Rose" with FindOne.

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

	// TODO: Build a []User slice of 5 users, call InsertMany, and FindOne for "Rose".
	_, _ = usersCollection, bson.D{}
	log.Println("TODO: bulk insert users")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: Bulk Insert Operations
// Insert multiple documents at once with InsertMany (mongo-driver/v2 accepts typed slices directly!).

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

	users := []User{
		{Name: "Edward", Age: 10},
		{Name: "Elise", Age: 20},
		{Name: "Caroline", Age: 25},
		{Name: "Rose", Age: 30},
		{Name: "Stacy", Age: 50},
	}

	res, err := usersCollection.InsertMany(ctx, users)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Inserted %d documents: %v\n", len(res.InsertedIDs), res.InsertedIDs)

	var found User
	filter := bson.D{{Key: "name", Value: "Rose"}}
	if err := usersCollection.FindOne(ctx, filter).Decode(&found); err != nil {
		log.Fatal(err)
	}
	log.Printf("Found Rose: %+v\n", found)
}
```
<!-- solution:end -->

</details>
