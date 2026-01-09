package main

import (
	"jwt/controller"
	"jwt/middleware"
	"jwt/models"
	"jwt/utils"

	"github.com/gin-gonic/gin"
)

func init() {
	models.SetupDb()
}
func main() {

	r := gin.Default()

	public:=r.Group("/api")
	public.POST("/register",controller.Signup)
	public.POST("/login",controller.Login)
	public.GET("/refresh",utils.Refresh)

	admin:=r.Group("/admin")
	admin.Use(middleware.Middleware())
	admin.GET("/user",controller.Getuser)

	r.Run(":8000")

}