package main

import (
	"github.com/asadlion11/the-mini-hotel/config"
	"github.com/asadlion11/the-mini-hotel/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	// Create a new Gin router
	router := gin.Default()
	// It's used once to initialize the connection.
	config.DbConnection()
	//Routes from routes folder(routes package)
	routes.HotelRoutes(router)
	routes.RoomsRoutes(router)
	// Start the server on port 8080(default)
	router.Run()
}