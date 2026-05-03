package gateway

import (
	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/gin-gonic/gin"
)

// DeleteRefreshToken removes the refresh token cookie.
func DeleteRefreshToken(c *gin.Context) {
	c.SetCookie(config.RefreshTokenName, "", -1, "", config.TopLevelDomain, false, false)
}

// SetRefreshTokenCookie sets the refresh token as an HTTP cookie.
func SetRefreshTokenCookie(c *gin.Context, token string) {
	c.SetCookie(config.RefreshTokenName, token, config.RefreshTokenMaxAge, "", config.TopLevelDomain, false, false)
}
