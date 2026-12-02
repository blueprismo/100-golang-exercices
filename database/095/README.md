# Exercise 95: MongoDB Aggregation Pipeline

## Grouping & Computing Statistics with `Aggregate`

MongoDB's aggregation pipeline processes documents through sequential stages (such as `$match`, `$group`, `$sort`). Always `defer cursor.Close(ctx)` and decode into a typed Go struct:

```go
groupStage := bson.D{{
    Key: "$group",
    Value: bson.D{
        {Key: "_id", Value: "$name"},
        {Key: "average_age", Value: bson.D{{Key: "$avg", Value: "$age"}}},
        {Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
    },
}}
```

## Your Task

Build the `$group` stage, execute `usersCollection.Aggregate(ctx, mongo.Pipeline{groupStage})`, decode all results into `[]NameStats`, and log each group's average age and count.

<!-- starter:start -->
```go
// Exercise: MongoDB Aggregation Pipeline
// Build a $group stage that groups users by "$name" and computes their average age
// and document count, then run Aggregate and print the results.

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

	// TODO: Build a $group pipeline stage and execute usersCollection.Aggregate(ctx, mongo.Pipeline{groupStage}).
	_, _ = usersCollection, bson.D{}
	log.Println("TODO: run aggregation pipeline")
}
```
<!-- starter:end -->

<details>
<summary>Solution:</summary>

<!-- solution:start -->
```go
// Exercise: MongoDB Aggregation Pipeline
// Group users by name to calculate average age and occurrence count.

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

type NameStats struct {
	Name       string  `bson:"_id"`
	AverageAge float64 `bson:"average_age"`
	Count      int     `bson:"count"`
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

	groupStage := bson.D{{
		Key: "$group",
		Value: bson.D{
			{Key: "_id", Value: "$name"},
			{Key: "average_age", Value: bson.D{{Key: "$avg", Value: "$age"}}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		},
	}}

	cursor, err := usersCollection.Aggregate(ctx, mongo.Pipeline{groupStage})
	if err != nil {
		log.Fatal(err)
	}
	defer cursor.Close(ctx)

	var results []NameStats
	if err := cursor.All(ctx, &results); err != nil {
		log.Fatal(err)
	}

	for _, stat := range results {
		log.Printf("Name: %s | Average age: %.1f | Count: %d\n", stat.Name, stat.AverageAge, stat.Count)
	}
}
```
<!-- solution:end -->

</details>
