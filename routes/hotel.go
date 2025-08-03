package routes

import (
	"github.com/asadlion11/mini-hotel/controllers"
	"github.com/gin-gonic/gin"
)

func HotelRoutes(router *gin.Engine) {
	router.GET("/", controllers.HotelController)
}