package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware checks the auth key
func AuthMiddleware(authSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authKey := c.GetHeader("x-ins-auth-key")

		if authKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "x-ins-auth-key header is required",
			})
			c.Abort()
			return
		}

		if authKey != authSecret {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid auth key",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
