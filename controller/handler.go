package controller

import (
	"jwt/models"
	"jwt/utils"

	"github.com/gin-gonic/gin"
)

func Signup(c *gin.Context) {
	var user models.User
	c.ShouldBindJSON(&user)
	models.DB.Create(&user)
	c.JSON(200,user)
}

func Login(c *gin.Context){
	var user, Find models.User
	c.ShouldBindJSON(&user)
	models.DB.Find(&Find,"username=?",user.Username)
	token,err:=utils.GenerateToken(&Find)
	if err !=nil{
		c.JSON(400,gin.H{"errr":err.Error()})
		return
	}


	c.JSON(200,token)
}