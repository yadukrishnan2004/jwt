package models

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `json:"username" binding:"required"`
	Password string	`json:"password" binding:"required"`
}

var DB *gorm.DB

func SetupDb() {
	var err error
	dsa := "host=localhost user=postgres password=1234 dbname=ecommerce  port=5432 sslmode=disable"
	DB,err=gorm.Open(postgres.Open(dsa),&gorm.Config{})
	if err !=nil {
		log.Fatal("faile to connect with db")
	}
	err=DB.AutoMigrate(&User{})
	if err !=nil {
		log.Fatal("faile to Automig")
	}
}
