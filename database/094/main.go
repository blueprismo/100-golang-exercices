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
