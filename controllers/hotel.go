package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HotelController(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
			"message": "Hello and Welcome to our hotel",
		})
}
