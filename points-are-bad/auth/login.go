package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"

	schema "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// Handler that verifies the user's credentials and logs the user in
func loginHandler(p *platform.PABApi, c *gin.Context) {
	var loginUser schema.LoginUser
	if err := c.BindJSON(&loginUser); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "could not handle request"})
		return
	}

	user, err := p.Driver.VerifyUserCredentials(loginUser.Email, loginUser.Password)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	createAndAttachTokens(c, user, http.StatusAccepted)
}
