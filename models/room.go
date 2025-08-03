package models

import "gorm.io/gorm"

//By default, GORM converts the struct name Room → table name rooms (lowercase, plural).
type Room struct {
	gorm.Model
	RoomID int `json:"id" gorm:"primaryKey;autoIncrement:true"`
	Type string `json:"type" gorm:"not null"`
}