package middleware

import (
	"net/http"

	"github.com/Raaandam/Application-Tracker/Server/ApplicationTrackerServer/utils"
	"github.com/gin-gonic/gin"
)

// a gin handler func but won't be used like other handler function
// this will be used to validate the access token and grant or prohibit access to protect endpoints
func AuthMiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := utils.GetAccessToken(c)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			c.Abort()
			return
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "No token provided"})
			c.Abort()
			return
		}

		claims, err := utils.ValidateToken(token)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Set("role", claims.Role)

		//should be only used inside MiddleWare
		c.Next()
	}
}
