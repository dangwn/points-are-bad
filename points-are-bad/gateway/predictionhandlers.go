package gateway

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

// getPlayerPredictionsHandler returns predictions for the authenticated user.
// @Summary Get current user predictions
// @Tags prediction
// @Security ApiKeyAuth
// @Produce json
// @Success 200 {array} schema.UserPredictionWithMatch
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /prediction [get]
func getPlayerPredictionsHandler(p *platform.PABApi, c *gin.Context) {
	user, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	preds, err := p.Driver.GetUserPredictionsByID(c.Request.Context(), user.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, preds)
}

// updatePlayerPredictionsHandler updates predictions for the authenticated user.
// @Summary Update predictions
// @Tags prediction
// @Security ApiKeyAuth
// @Accept json
// @Param payload body []schema.UserPrediction true "Predictions"
// @Success 202 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /prediction [put]
func updatePlayerPredictionsHandler(p *platform.PABApi, c *gin.Context) {
	user, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	var preds []schema.UserPrediction
	if err := c.BindJSON(&preds); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.UpdateUserPredictions(c.Request.Context(), user.Id, preds); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
	p.Logger.Info("User [" + user.Id + "] updated predictions")
}
