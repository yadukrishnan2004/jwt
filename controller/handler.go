package controller

import (
	"jwt/models"

	"github.com/gin-gonic/gin"
)

func Signup(c *gin.Context) {
	var user models.User
	c.ShouldBindBodyWithJSON(&user)
	models.DB.Create(&user)
	c.JSON(200,user)
}