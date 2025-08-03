package routes

import (
	"github.com/asadlion11/the-mini-hotel/controllers"
	"github.com/gin-gonic/gin"
)

func RoomsRoutes(router *gin.Engine) {
	router.GET("/rooms", controllers.GetRooms)
	router.GET("/rooms/:id", controllers.GetRoomByID)
	router.POST("/add-room", controllers.AddRoom)
	router.PUT("/update-room/:id", controllers.UpdateRoom)
	router.DELETE("/delete-room/:id", controllers.DeleteRoom)
}
