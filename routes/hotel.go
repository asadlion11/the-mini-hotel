package routes

import (
	"github.com/asadlion11/the-mini-hotel/controllers"
	"github.com/gin-gonic/gin"
)

func HotelRoutes(router *gin.Engine) {
	router.GET("/", controllers.HotelController)
}