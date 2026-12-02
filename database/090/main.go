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
