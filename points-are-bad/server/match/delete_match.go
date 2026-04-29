package match

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func deleteMatchHandler(p *platform.PABApi, c *gin.Context) {
	var matchId schema.MatchIdOnly
	if err := c.BindQuery(&matchId); err != nil {
		c.AbortWithStatusJSON(
			http.StatusBadRequest,
			gin.H{"error": "could not bind match Id from request"},
		)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.DeleteMatchById(matchId.Id); err != nil {
		c.AbortWithStatusJSON(
			http.StatusInternalServerError, gin.H{
				"error": "could not get match info from db",
			})
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusNoContent)
	p.Logger.Info("Match with Id '" + matchId.Id + "' deleted")
}
