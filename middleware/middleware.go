package middleware

import (
	"net/http"
	"strings"

	"jwt/utils"

	"github.com/gin-gonic/gin"
)

func Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
			cookie, err := c.Cookie("Access")
			if err != nil || strings.TrimSpace(cookie) == "" {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
				return
			}
		claims, err := utils.ValidateAccessToken(cookie)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set("user", claims)
		c.Next()
	}
}
