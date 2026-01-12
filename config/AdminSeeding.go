package config

import (
	"jwt/models"
	"jwt/utils"
)

func AdminSeeding() {
	pass:=utils.Hash("admin123")
	Admin := models.UserTable{
		Username: "admin",
		Email: "admin@gmail.com",
		Password: pass,
	}
	Db.FirstOrCreate(&Admin,models.UserTable{Username: "admin"})
}