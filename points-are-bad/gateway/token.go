package gateway

import (
	"github.com/gin-gonic/gin"
	"github.com/dangwn/points-are-bad/points-are-bad/config"
)

func DeleteRefreshToken(c *gin.Context) {
	c.SetCookie(config.REFRESH_TOKEN_NAME, "", -1, "", config.TOP_LEVEL_DOMAIN, false, false)
}

func SetRefreshTokenCookie(c *gin.Context, token string) {
	c.SetCookie(config.REFRESH_TOKEN_NAME, token, config.REFRESH_TOKEN_MAX_AGE, "", config.TOP_LEVEL_DOMAIN, false, false)
}
