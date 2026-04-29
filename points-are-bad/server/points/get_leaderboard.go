package points

import (
	"net/http"

	"github.com/gin-gonic/gin"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

func getLeaderboardHandler(p *platform.PABApi, c *gin.Context) {
	var limOff schema.LimitOffset
	if err := c.BindQuery(&limOff); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if limOff.Limit == 0 {
		limOff.Limit = 10
	}

	leaderboard, err := p.Driver.GetLeaderboard(limOff.Limit, limOff.Offset)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}
