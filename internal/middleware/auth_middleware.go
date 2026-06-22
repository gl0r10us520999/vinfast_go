package middleware

import (
	"net/http"
	"vinfast_go/internal/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("admin_token")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "authentication required",
			})
			c.Abort()
			return
		}
		claims, err := utils.ValidateJWTToken(
			tokenString,
		)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})
			c.Abort()
			return
		}
		c.Set(
			"admin_id",
			claims.AdminID,
		)
		c.Set(
			"username",
			claims.Username,
		)
		c.Next()
	}
}
