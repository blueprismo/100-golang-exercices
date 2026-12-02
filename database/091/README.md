# Exercise 91: MongoDB Collections

## Creating & Accessing Collections

In MongoDB, documents live inside **collections** within a **database**:

```go
db := client.Database("TestCluster")
_ = db.CreateCollection(ctx, "users")
usersCollection := db.Collection("users")
```

> **Note:** We use a regular (non-capped) collection so subsequent exercises can freely update and delete documents!

## Your Task

Create a `"users"` collection in `"TestCluster"` with `db.CreateCollection`, obtain a collection handle with `db.Collection("users")`, and log its name.

<!-- starter:start -->
```go
// Exercise: MongoDB Collections
// Connect to MongoDB, create a "users" collection in the "TestCluster" database,
// and print its name.

package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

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

	// TODO: Create a "users" collection in client.Database("TestCluster") with CreateCollection,
	// then get a handle with db.Collection("users") and log its name.
	_ = client
	log.Println("TODO: create users collection")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: MongoDB Collections
// Create and inspect a collection in MongoDB using mongo-driver/v2.

package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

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

	db := client.Database("TestCluster")
	if err := db.CreateCollection(ctx, "users"); err != nil {
		log.Printf("create collection (may already exist): %v", err)
	}

	usersCollection := db.Collection("users")
	log.Println("Collection:", usersCollection.Name())
}
```
<!-- solution:end -->

</details>
