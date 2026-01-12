package main

import (
	"jwt/config"
	"jwt/controller"
	"jwt/middleware"

	"github.com/gin-gonic/gin"
)

func init() {
	config.ConnectDB()
	config.AdminSeeding()
}
func main(){
	r:=gin.Default()
	r.POST("signup",controller.SignUp)
	r.POST("login",controller.Login)
	r.POST("logout",controller.Logout)
	r.POST("refresh",controller.Refresh)


	admin:=r.Group("/admin")
	admin.Use(middleware.Middleware())
	admin.GET("/get",controller.GetUsers)
	r.Run(":8080")
}