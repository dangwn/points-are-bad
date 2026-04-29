package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// Handler that uses a refresh token to create new access and refresh
// tokens by getting a user from the db
func refreshHandler(p *platform.PABApi, c *gin.Context) {
	var token schema.Token
	if err := c.BindJSON(&token); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "could not handle request"})
		return
	} else if token.TokenType != "refresh" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "incorrect token type"})
		return
	}

	userId, err := jwtDecode(token.AccessToken, "refresh")
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	user, err := p.Driver.GetUserById(userId)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	createAndAttachTokens(c, user, http.StatusAccepted)
}
