package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"

	schema "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func updateUsernameHandler(p *platform.PABApi, c *gin.Context) {
	var username schema.Username
	if err := c.BindJSON(&username); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
		return
	}

	if err := p.Driver.UpdateUsernameByUserId(username.Id, username.Username); err != nil {
		c.AbortWithStatusJSON(
			http.StatusForbidden,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.Status(http.StatusAccepted)
}

func updatePasswordHandler(p *platform.PABApi, c *gin.Context) {
	var pass schema.ComparePassword
	if err := c.BindJSON(&pass); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": err.Error()},
		)
		return
	}

	if err := p.Driver.UpdatePasswordByUserId(pass.Id, pass.CurrentPassword, pass.NewPassword); err != nil {
		c.AbortWithStatusJSON(
			http.StatusForbidden,
			gin.H{"error": err.Error()},
		)
		return
	}

	c.Status(http.StatusAccepted)
}
