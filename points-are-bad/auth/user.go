package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"

	schema "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// Handler that creates a new user and zeros the user's points etc
func newUserHandler(p *platform.PABApi, c *gin.Context) {
	var newUser schema.NewUser
	if err := c.BindJSON(&newUser); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": "could not handle request"},
		)
		return
	}

	user, err := p.Driver.CreateUser(newUser.Username, newUser.Email, newUser.Password)
	if err != nil {
		c.AbortWithStatusJSON(
			http.StatusForbidden,
			gin.H{"error": err.Error()},
		)
		return
	}

	if err := p.Driver.PopulatePredictionsByUserId(user.Id); err != nil {
		p.Driver.DeleteUserById(user.Id)
		c.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
		return
	}

	createAndAttachTokens(c, user, http.StatusCreated)
}

// Handler that deletes user from db
func deleteUserHandler(p *platform.PABApi, c *gin.Context) {
	var userId schema.UserId
	if err := c.BindJSON(&userId); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "could not handle request"})
		return
	}

	if err := p.Driver.DeleteUserById(userId.Id); err != nil {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
