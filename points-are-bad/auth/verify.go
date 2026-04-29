package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// Handler for triggering a new user verification email being sent by publishing an
// email message to the email server
// Downstream email server will set the verification with user email in redis
func verifyNewUserHandler(p *platform.PABApi, c *gin.Context) {
	var email schema.EmailAddress
	if err := c.BindJSON(&email); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "could not handle request"})
		return
	}

	if p.Driver.EmailExists(email.Email) {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "email exists"})
		return
	}

	payload := map[string]string{"email": email.Email}
	if err := p.Publisher.Send("email-verify", payload, map[string]interface{}{}); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusAccepted)
}
