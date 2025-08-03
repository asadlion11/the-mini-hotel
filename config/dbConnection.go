package config

import (
	"github.com/asadlion11/the-mini-hotel/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//DB is a global: You use this everywhere else in your app to perform database operations.
var DB *gorm.DB //*gorm.DB is GORM DB type
// DbConnection initializes the database connection and creating tables by usig AutoMigrate.
// It is called once in main.go to set up the database connection.
func DbConnection() {
	db, err := gorm.Open(postgres.Open("postgres://asad:az11@localhost:5433/miniHotelDB?sslmode=disable"), &gorm.Config{})

	if err != nil {
		panic("Failed to connect the database")
	}
	//AutoMigrate will create the table if it does not exist
	//and will not create it if it already exists
	db.AutoMigrate(&models.Room{})
	DB = db
}
