package config

import (
	"jwt/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var Db *gorm.DB

func ConnectDB() error {
	var err error
	DSN := "host=localhost user=postgres password=1234 dbname=ecommerce port=5432 sslmode=disable"

	Db, err = gorm.Open(postgres.Open(DSN), &gorm.Config{})
	if err != nil {
		log.Fatal("faile to connect data base")
		return err
	}
	Db.AutoMigrate(&models.UserTable{})
	return nil
}

func FindUser(e string) (*models.UserTable, error) {
	var user models.UserTable
	if err := Db.Where("email=?", e).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// FindUserByID returns a user by numeric ID
func FindUserByID(id uint) (*models.UserTable, error) {
	var user models.UserTable
	if err := Db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func AllUser() ([]models.UserTable, error) {
	var user []models.UserTable
	if err := Db.Find(&user).Error; err != nil {
		return nil, err
	}
	return user, nil
}
