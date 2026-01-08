package main

import (
	"jwt/controller"

	"github.com/gin-gonic/gin"
)

func init() {

}
func main() {

	r := gin.Default()

	public:=r.Group("/api")
	public.POST("/register",controller.Signup)

	r.Run(":8000")

}