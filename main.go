package main

import (
	"jwt/controller"
	"jwt/models"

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

	r.Run(":8000")

}