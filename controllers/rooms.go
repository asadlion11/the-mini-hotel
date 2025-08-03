package controllers

import (
	"net/http"

	"github.com/asadlion11/the-mini-hotel/config"
	"github.com/asadlion11/the-mini-hotel/models"
	"github.com/gin-gonic/gin"
)

func GetRooms(c *gin.Context) {
	rooms := []models.Room{} // Declare and initialize an empty slice to hold Room records.
	config.DB.Find(&rooms) // Query all rows from the 'rooms' table and store them in the slice.
	c.IndentedJSON(http.StatusOK, rooms) // Send the slice as a JSON response with HTTP 200 OK.
}

func GetRoomByID(c *gin.Context) {
	id := c.Param("id")
	var room models.Room // Declare a variable to hold the Room record.
	//find room by id
	result := config.DB.First(&room, id)
	if result.Error != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"error": "Room not found pls check the ID",
		})
		return
	}
	c.IndentedJSON(http.StatusOK, room) // Send the found room as a JSON response with HTTP 200 OK.
}

func AddRoom(c *gin.Context) {
	var room models.Room
	c.BindJSON(&room) // Binds/Joins the JSON from the request body into the room variable by passing its pointer (&room).
	config.DB.Create(&room) // tells GORM to take the data inside room and insert it as a new row into the rooms table (assuming models.Room is mapped to that table).
	c.IndentedJSON(http.StatusCreated,gin.H{
		"message": "Roomn created sucessfully",
	})
}

func UpdateRoom(c *gin.Context) {
	id := c.Param("id")
	var room models.Room
	result := config.DB.First(&room, id)
	if result.Error != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"error": "Room not found pls check the ID",
		})
		return
	}
	// Bind new JSON data into the existing room struct
		if err := c.BindJSON(&room); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON data",
		})
		return
	}
	config.DB.Save(&room) // Save the updated room record to the database.
	c.IndentedJSON(http.StatusOK, gin.H{
		"message": "Room updated successfully",
	})
}

func DeleteRoom(c *gin.Context) {
	id := c.Param("id")
	var room models.Room
	// search for the room by ID
	// If the room is not found, return a 404 Not Found error.
	result := config.DB.First(&room, id)
	if result.Error != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"error": "Room not found pls check the ID",
		})
		return
	}
	// Delete the room record from the database
	config.DB.Delete(&room)
	c.IndentedJSON(http.StatusOK, gin.H{
		"message": "Room deleted successfully",
	})
}