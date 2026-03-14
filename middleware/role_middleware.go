package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RoleMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {

		roleInterface, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		role := roleInterface.(string)

		if role != requiredRole {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access forbidden: insufficient permissions",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
