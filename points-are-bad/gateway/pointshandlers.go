package gateway

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

// getPlayerPointsHandler returns points for the authenticated user.
// @Summary Get current user points
// @Tags points
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {object} schema.Score
// @Failure 403 {string} string
// @Failure 500 {string} string
// @Router /points [get]
func getPlayerPointsHandler(p *platform.PABApi, c *gin.Context) {
	currentUser, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusForbidden)
		p.Logger.Debug(err)
		return
	}

	points, err := p.Driver.GetPointsByUserID(c.Request.Context(), currentUser.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, points)
}

// getLeaderboardHandler returns leaderboard entries.
// @Summary Get leaderboard
// @Tags points
// @Produce json
// @Param limit query int false "Result limit"
// @Param offset query int false "Result offset"
// @Success 200 {array} schema.LeaderboardUser
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /points/leaderboard [get]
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

	leaderboard, err := p.Driver.GetLeaderboard(c.Request.Context(), limOff.Limit, limOff.Offset)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, leaderboard)
}

// calculatePointsHandler recalculates points for all users.
// @Summary Calculate points
// @Tags points
// @Security ApiKeyAuth
// @Success 202 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /points/calculate [post]
func calculatePointsHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	if err := p.Driver.UpdatePoints(c.Request.Context(), config.NullPredictionPenalty); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
	p.Logger.Info("Admin updated points")
}
