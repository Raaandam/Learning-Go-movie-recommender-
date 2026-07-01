package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/database"
	"github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var movieCollection *mongo.Collection = database.OpenCollection("movie")

// create a validator object
var validate = validator.New()

func GetMovies() gin.HandlerFunc {
	//gin.context is central request/response object(wraps everything about the current HTTP transaction)
	return func(c *gin.Context) {
		//this is such that no matter what happens it will cut all resources allocated in 100s
		//wherever ctx is passed (eg: database query), it has 100s to finish
		//context.bg() creates a blank empty context
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		//if query completes faster than 100 cancel will destroy the timer
		defer cancel()

		var movies []models.Movie
		//using Find on mongoDB collection object
		//cursor can be used to page through the results hence named such
		cursor, err := movieCollection.Find(ctx, bson.M{})

		//cursor may be nil if lets say database is offline and it will crash if .close is called before checking error
		if err != nil {
			//gives 500 error
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movies."})
			//so that execution of code discontinues at this point
			return
		}
		//resources are cleared up no matter what happens, basically memory management of database queries
		defer cursor.Close(ctx)

		if err = cursor.All(ctx, &movies); err != nil {
			//failed to insert movies cursorinto the movies array var
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode movies."})
			return
		}

		c.JSON(http.StatusOK, movies)

	}
}

func GetMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		movieID := c.Param("imdb_id")

		if movieID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Movie ID is required"})
			return
		}

		var movie models.Movie

		err := movieCollection.FindOne(ctx, bson.M{"imdb_id": movieID}).Decode(&movie)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Movie not found"})
			return
		}

		c.JSON(http.StatusOK, movie)
	}
}

// type HandlerFunc func(*Context) not sure but this is what it calls maybe
func AddMovie() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		//go routines allow to run concurrent operations(i guess) and still be lightweight(can be framed better)
		var movie models.Movie
		if err := c.ShouldBindJSON(&movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		//install a go package called go playground(validation package, remember movie models validation required)
		if err := validate.Struct(movie); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation Failed", "details": err.Error()})
			return
		}

		result, err := movieCollection.InsertOne(ctx, movie)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add movie"})
			return
		}

		c.JSON(http.StatusCreated, result)
	}
}
