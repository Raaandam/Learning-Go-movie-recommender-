package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// it is necessary to return a pointer cause when go returns a variable it makes a copy of it
// making a copy of database would create seperate connection pools and may crash the database server
func DBInstance() *mongo.Client {
	err := godotenv.Load(".env") //if error then deployed without any .env file(obv)
	if err != nil {
		log.Println("Warning: unable to find .env")
	}

	MongoDB := os.Getenv("MONGODB_URI")
	if MongoDB == "" {
		log.Fatal("MONGODB_URI not set")
	}

	fmt.Println("MONGODB_URI: ", MongoDB)

	//mongo is used to perform actions like connecting to a database
	//options.Client() just holds data, method chaining happens onto it to define settings
	clientOptions := options.Client().ApplyURI(MongoDB)

	//options to fine tune those actions like setting a connectiontimeout or sorting queries
	//mongo.Connect actually executes
	client, err := mongo.Connect(clientOptions) //sets up connection pool(no actual TCP yet)
	// actual TCP connection happens when query like Find(), InsertOne(), etc.

	// mongo.Connect(clientOptions) return a *mongo.Client which is a handle/manager and is used to get data(I think)
	/*
		The Full Flow
		options.Client()          →  blank config struct
			.ApplyURI(uri)          →  filled config struct
				mongo.Connect(opts)   →  *mongo.Client (no TCP yet)
					client.Ping(...)    →  first real TCP connection ✓
					client.Database()   →  scopes to a DB
						.Collection()     →  scopes to a collection
							.FindOne()      →  actual query over TCP

	*/

	if err != nil {
		return nil // for now let it be nil
	}

	return client
}

var Client *mongo.Client = DBInstance()

func OpenCollection(CollectionName string) *mongo.Collection { // *mongo.Collection is what func will return
	// unnecessary reloading of env, load it once in main.go or DBInstance
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: unable to find .env")
	}

	databaseName := os.Getenv("DATABASE_NAME")

	//suggested by claude
	if databaseName == "" {
		log.Fatal("DATABASE_NAME env var is not set")
	}

	fmt.Println("DATABASE_NAME: ", databaseName)

	collection := Client.Database(databaseName).Collection(CollectionName) //collection never return nil always a struct even if it doesn't exist

	if collection == nil {
		return nil
	}

	return collection
}
