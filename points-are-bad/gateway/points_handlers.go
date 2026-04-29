package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	platform "github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
)

func getPlayerPointsHandler(p *platform.PABApi, c *gin.Context) {
	currentUser, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	points, err := p.Driver.GetPointsByUserId(currentUser.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, points)
}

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

func calculatePointsHandler(p *platform.PABApi, c *gin.Context) {
	user, err := GetCurrentUser(c)
	if err != nil || !user.IsAdmin {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	if err := p.Driver.UpdatePoints(config.NULL_PREDICTION_PENALTY); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
	p.Logger.Info("User [" + user.Id + "] updated points")
}
