package middleware

import (
	//"net/http"

	"github.com/gin-gonic/gin"

	"github.com/archi0001/CTF_Platform_New_Front/internal/service"
)

// // Middleware админ
// func AdminMiddleware() func(c *gin.Context) {
// 	return func(c *gin.Context) {
// 		userData, exists := c.Get("user")
// 		if !exists {
// 			c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
// 			return
// 		}

// 		claims := userData.(*Claims)

// 		if claims.Role != "admin" {
// 			c.AbortWithStatusJSON(403, gin.H{"error": "forbidden"})
// 			return
// 		}

// 		c.Next()
// 	}
// }

// AdminMiddleware проверяет права администратора
func AdminMiddleware(userService *service.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {

		userID, exists := c.Get("user_id")
		if !exists {
			c.AbortWithStatusJSON(401, gin.H{
				"error":   "unauthorized",
				"message": "User not authenticated",
			})
			return
		}

		user, err := userService.GetByID(c.Request.Context(), userID.(uint))
		if err != nil {
			c.AbortWithStatusJSON(500, gin.H{
				"error":   "internal_server_error",
				"message": "Failed to get user information",
			})
			return
		}

		if user.Role != "admin" {
			c.AbortWithStatusJSON(403, gin.H{
				"error":   "forbidden",
				"message": "Admin access required",
			})
			return
		}

		c.Next()
	}
}
