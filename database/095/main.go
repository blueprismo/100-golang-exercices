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
