package match

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func createMatchHandler(p *platform.PABApi, c *gin.Context) {
	var newMatch schema.MatchInfo
	if err := c.BindJSON(&newMatch); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": "could not bind json in request"},
		)
		return
	}

	match, err := p.Driver.CreateMatch(newMatch)
	if err != nil {
		c.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
	}

	if err := p.Driver.PopulatePredictionsByMatchId(match.Id); err != nil {
		p.Driver.DeleteMatchById(match.Id)
		c.AbortWithStatusJSON(
			http.StatusInternalServerError,
			gin.H{"error": err.Error()},
		)
	}

	c.JSON(http.StatusCreated, match)
	p.Logger.Info("Match with Id '" + match.Id + "' created")
}
