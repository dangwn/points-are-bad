package gateway

import (
	"fmt"
	"net/http"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/timeutil"
	"github.com/gin-gonic/gin"
)

// getPredictionConfigHandler returns prediction window configuration values.
// @Summary Get prediction config
// @Tags prediction
// @Produce json
// @Success 200 {object} schema.PredictionCutoffConfig
// @Router /prediction/config [get]
func getPredictionConfigHandler(p *platform.PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, schema.PredictionCutoffConfig{PredictionCutoffTimeUTC: p.GetPredictionCutoffTimeUTC()})
}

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
// @Failure 409 {string} string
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

	if len(preds) > 0 {
		userPredictions, err := p.Driver.GetUserPredictionsByID(c.Request.Context(), user.Id)
		if err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			p.Logger.Debug(err)
			return
		}

		predByID := make(map[string]schema.UserPredictionWithMatch, len(userPredictions))
		for _, userPrediction := range userPredictions {
			predByID[userPrediction.PredictionId] = userPrediction
		}

		cutoff := p.GetPredictionCutoffTimeUTC()
		nowUTC := time.Now().UTC()

		for _, pred := range preds {
			userPred, ok := predByID[pred.PredictionId]
			if !ok {
				c.AbortWithStatus(http.StatusBadRequest)
				return
			}

			isLocked, err := predictionLockedAt(nowUTC, userPred.Match, cutoff)
			if err != nil {
				c.AbortWithStatus(http.StatusInternalServerError)
				p.Logger.Debug(err)
				return
			}

			if isLocked {
				c.AbortWithStatus(http.StatusConflict)
				return
			}
		}
	}

	if err := p.Driver.UpdateUserPredictions(c.Request.Context(), user.Id, preds); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusAccepted)
	p.Logger.Info("User [" + user.Id + "] updated predictions")
}

func predictionLockedAt(nowUTC time.Time, match schema.Match, cutoffTimeUTC string) (bool, error) {
	if match.Date == nil {
		return false, fmt.Errorf("match_date is required for prediction lock evaluation")
	}

	matchDate := match.Date.String()
	isLocked, err := timeutil.IsPredictionLockedUTC(nowUTC, matchDate, match.MatchTimeUTC, cutoffTimeUTC)
	if err != nil {
		return false, err
	}

	return isLocked, nil
}
