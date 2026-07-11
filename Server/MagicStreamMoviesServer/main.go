package main

import (
	"fmt"

	"github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/routes"
	"github.com/gin-gonic/gin"
)

func main() {

	//github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer

	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, MagicStreamMovies")
	})

	routes.SetupUnProtectedRoots(router)
	routes.SetupProtectedRoots(router)

	//postman is required for this to work

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server", err)
	}

}
