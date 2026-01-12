package models

import "gorm.io/gorm"

// ----------Db model----------

type UserTable struct{
	gorm.Model
	Username string 
	Email	 string 
	Password string
	Role 	 string
}

type Input struct{
	Name 	 string `json:"name"`
	Email 	 string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=4"`
}

