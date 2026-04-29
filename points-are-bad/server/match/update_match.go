package match

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func updateMatchHandler(p *platform.PABApi, c *gin.Context) {
	var updatedMatch schema.Match
	if err := c.BindJSON(&updatedMatch); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": "could not bind json in request"},
		)
		return
	}

	if err := p.Driver.UpdateMatch(updatedMatch); err != nil {
		c.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"error": err},
		)
	}

	c.Status(http.StatusAccepted)
	p.Logger.Info("Match with Id '" + updatedMatch.Id + "' updated")
}
