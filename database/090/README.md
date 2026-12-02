# Exercise 90: MongoDB Connection Setup

## Connecting with MongoDB Go Driver v2

MongoDB's official Go Driver **v2** (`go.mongodb.org/mongo-driver/v2`) simplifies connection setup:

```go
client, err := mongo.Connect(options.Client().ApplyURI(uri))
```

Notice `mongo.Connect` no longer takes a `context.Context` argument — instead, pass a timeout context to `client.Ping(ctx, nil)` and `client.Disconnect(ctx)`.

### Prerequisites

Start a local MongoDB instance (or use a free MongoDB Atlas cluster):

```bash
docker run -d --name mongo -p 27017:27017 mongo:latest
```

Create a `.env` file (or export the variable):

```env
MONGODB_URI=mongodb://localhost:27017
```

## Your Task

1. Load `.env` with `godotenv.Load()` and read `MONGODB_URI`.
2. Connect with `mongo.Connect(options.Client().ApplyURI(uri))`.
3. Defer `client.Disconnect(ctx)` and verify connectivity with `client.Ping(ctx, nil)`.

<!-- starter:start -->
```go
// Exercise: MongoDB Connection Setup (mongo-driver/v2)
// 1. Create a ".env" file with MONGODB_URI=<your connection string>.
// 2. Load .env with godotenv.Load(), read MONGODB_URI, connect with mongo.Connect,
//    ping the database with a timeout context, and disconnect via defer.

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
	// TODO: Load .env, read os.Getenv("MONGODB_URI"), connect with mongo.Connect,
	// defer client.Disconnect, and verify connectivity with client.Ping.
	_, _, _, _, _, _ = context.WithTimeout, time.Second, godotenv.Load, os.Getenv, mongo.Connect, options.Client
	log.Println("TODO: connect to MongoDB")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: MongoDB Connection Setup (mongo-driver/v2)
// Establish and verify a connection to MongoDB using a timeout context.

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
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	log.Println("Successfully connected to MongoDB!")
}
```
<!-- solution:end -->

</details>
