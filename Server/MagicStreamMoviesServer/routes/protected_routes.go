package routes

import (
	controller "github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/controllers"
	"github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/middleware"
	"github.com/gin-gonic/gin"
)

func SetupProtectedRoots(router *gin.Engine) {
	router.Use(middleware.AuthMiddleWare())

	router.GET("/movie/:imdb_id", controller.GetMovie())
	router.POST("/addmovie", controller.AddMovie())

}
