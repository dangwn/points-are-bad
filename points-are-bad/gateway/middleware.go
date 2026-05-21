package gateway

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/gin-gonic/gin"
)

// CorsMiddleware returns gin middleware that sets CORS headers for the configured frontend domain.
func CorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", config.FrontendDomain)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func AttachSessionUserMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token != "" {
			user, err := decodeAccessToken(token)
			if err == nil {
				SetSessionUser(c, user)
			}
		}
		c.Next()
	}
}

func RequireAuthenticatedUserMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := GetSessionUser(c); !ok {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
}

func RequireAdminUserMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := GetSessionUser(c)
		if !ok || !user.IsAdmin {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
}
