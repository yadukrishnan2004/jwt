package middleware

import (
	"jwt/utils"

	"github.com/gin-gonic/gin"
)

func Middleware()gin.HandlerFunc {
	return func (c *gin.Context){
		token,err:=c.Cookie("Auth")
		if err!=nil {
			c.JSON(400,gin.H{"err":"no cookie found"})
			c.Abort()
			return 
		}

		claims,errr:=utils.ValidateToken(token)
		if errr !=nil {
			c.JSON(400,gin.H{"err":"climes are not valide"})
			c.Abort()
			return 
		}

		c.Set("claime",claims)

	}


}