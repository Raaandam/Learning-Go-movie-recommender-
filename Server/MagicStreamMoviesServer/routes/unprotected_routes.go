package routes

import (
	controller "github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/controllers"
	"github.com/gin-gonic/gin"
)

func SetupUnProtectedRoots(router *gin.Engine) {

	router.GET("/movies", controller.GetMovies())
	//: can be used for url
	router.POST("/register", controller.RegisterUser())
	router.POST("/login", controller.LoginUser())
}
