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
	c.JSON(200, user)
}

func Login(c *gin.Context) {
	var user, Find models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	models.DB.Find(&Find, "username = ?", user.Username)
	if Find.ID == 0 || Find.Password != user.Password {
		c.JSON(400, gin.H{"error": "invalid credentials"})
		return
	}
	token, err := utils.GenerateToken(Find.Username)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	refreshtoken, errr := utils.GenerateRefreshtoken(Find.Username)
	if errr != nil {
		c.JSON(400, gin.H{"error": "could not generate refresh token"})
		return
	}

	c.SetCookie("Auth", token, 15*60, "/", "localhost", false, true)
	c.SetCookie("refresh", refreshtoken, 7*24*60*60, "/", "localhost", false, true)

	c.JSON(200, gin.H{"access_token": token})
}

func Getuser(c *gin.Context){
	climes, exists:=c.Get("claime")
	if !exists {
		c.JSON(400, gin.H{"error": "claim not found"})
		return
	}
	c.JSON(200,climes)
}
