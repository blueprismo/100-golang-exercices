# Exercise 92: BSON and Document Insertion

## BSON Struct Tags & `InsertOne`

MongoDB stores documents in **BSON** (Binary JSON). Annotate your Go structs with `bson` tags to control field names cleanly:

```go
type User struct {
    Name string `bson:"name"`
    Age  int    `bson:"age"`
}
```

Insert a single document with `usersCollection.InsertOne(ctx, newUser)`.

## Your Task

Create a `User{Name: "John", Age: 24}`, insert it into the `"users"` collection with `InsertOne`, and log `res.InsertedID`.

<!-- starter:start -->
```go
// Exercise: BSON and Document Insertion
// Define a User struct with bson struct tags (Name, Age) and insert a document
// into the "users" collection using InsertOne.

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

	// TODO: Create a User{Name: "John", Age: 24} and insert it with usersCollection.InsertOne.
	_ = usersCollection
	log.Println("TODO: insert a user document")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: BSON and Document Insertion
// Insert a Go struct as a BSON document using InsertOne.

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
	newUser := User{Name: "John", Age: 24}

	res, err := usersCollection.InsertOne(ctx, newUser)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Inserted user with ID: %v\n", res.InsertedID)
}
```
<!-- solution:end -->

</details>
