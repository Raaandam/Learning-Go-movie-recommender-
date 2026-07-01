package main

import (
	"fmt"

	controller "github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/controllers"
	"github.com/gin-gonic/gin"
)

func main() {

	//github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer

	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, MagicStreamMovies")
	})

	router.GET("/movies", controller.GetMovies())
	//: can be used for url
	router.GET("/movie/:imdb_id", controller.GetMovie())
	router.POST("/addmovie", controller.AddMovie())
	router.POST("/register", controller.RegisterUser())

	//postman is required for this to work

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server", err)
	}

}
