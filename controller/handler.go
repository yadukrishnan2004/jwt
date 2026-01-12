package controller

import (
	"jwt/config"
	"jwt/models"
	"jwt/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func SignUp(c *gin.Context) {

	var user models.Input
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(401, gin.H{"error": "wrong type of credential"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(user.Email))
	name := strings.ToLower(strings.TrimSpace(user.Name))
	passw := strings.TrimSpace(user.Password)
	pass := utils.Hash(passw)

	var users models.UserTable
	users.Email = email
	users.Username = name
	users.Password = pass
	users.Role = "user"
	if err := config.Db.Create(&users).Error; err != nil {
		c.JSON(400, gin.H{"error": "Something wrong user now created at Db"})
		return
	}

	c.JSON(200, gin.H{"name": users.Username, "Role": users.Role})

}
func Login(c *gin.Context) {
	var user models.Input
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": "enter an valid input"})
		return
	}

	Users, err := config.FindUser(user.Email)
	if err != nil {
		c.JSON(400, gin.H{"error": "user not found"})
		return
	}

	if err := utils.CheckHash(Users.Password, user.Password); err != nil {
		c.JSON(400, gin.H{"error": "invalid password"})
		return
	}

	Access, err := utils.GenerateAccessToken(Users.ID, Users.Role)
	if err != nil {
		c.JSON(400, gin.H{"error": "faile to create token"})
		return
	}

	c.SetCookie("Access", Access, 15*60, "/", "", false, false)

	Refresh, erro := utils.GenerateRefreshtoken(Users.ID, Users.Role)
	if erro != nil {
		c.JSON(400, gin.H{"error": "faile to create Refresh token "})
		return
	}
	c.SetCookie("Refresh", Refresh, 24*7*60*60, "/", "", false, true)

	c.JSON(200, gin.H{"status": "Login", "user": Users.Username})

}

// Refresh validates the refresh token and issues new tokens
// func Refresh(c *gin.Context) {
// 	// Prefer cookie for refresh token (HttpOnly)
// 	token, err := c.Cookie("Refresh")
// 	if err != nil || strings.TrimSpace(token) == "" {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
// 		return
// 	}

// 	claims, err := utils.ValidateRefreshToken(token)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
// 		return
// 	}

// 	// Ensure the user still exists
// 	usr, err := config.FindUserByID(claims.UserID)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": "user not found"})
// 		return
// 	}

// 	access, err := utils.GenerateAccessToken(usr.ID, usr.Role)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create access token"})
// 		return
// 	}

// 	refresh, err := utils.GenerateRefreshtoken(usr.ID, usr.Role)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create refresh token"})
// 		return
// 	}

// 	// Set cookies (keep same flags as Login)
// 	c.SetCookie("Access", access, 15*60, "/", "", false, false)
// 	c.SetCookie("Refresh", refresh, 24*7*60*60, "/", "", false, true)

// 	c.JSON(http.StatusOK, gin.H{"status": "tokens refreshed"})
// }

func GetUsers(c *gin.Context) {
	user, err := config.AllUser()
	if err != nil {
		c.JSON(400, gin.H{"error": err})
		return
	}
	c.JSON(200, user)
}

func Logout(c *gin.Context) {
	c.SetCookie("Access", "", -1, "/", "", false, true)
	c.SetCookie("Refresh", "", -1, "/", "", false, true)
	c.JSON(200, gin.H{"status": "Yor are now log out"})
}


func Refresh(c *gin.Context){
	token,err:=c.Cookie("Refresh")
	if err != nil || strings.TrimSpace(token)== "" {
		c.JSON(400,gin.H{"error":"please login once again"})
		return
	}

	Jwt,erro:=utils.ValidateRefreshToken(token)
	if erro != nil {
		c.JSON(400,gin.H{"error":"this is not a valid refresh token please login again"})
		return
	}
var use models.UserTable
	if err:=config.Db.Where("id=?",Jwt.UserID).First(&use).Error;err != nil {
		c.JSON(400,gin.H{"error":"please login once again"})
		return
	}
	acc,erroo:=utils.GenerateAccessToken(use.ID,use.Role)
	if erroo !=nil {
		c.JSON(400,gin.H{"error":"please login once again"})
		return
	}
	c.SetCookie("Access", acc, 15*60, "/", "", false, false)
	c.JSON(http.StatusOK, gin.H{"status": "tokens refreshed"})

}