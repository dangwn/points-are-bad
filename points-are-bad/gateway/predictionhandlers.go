package gateway

import (
	"errors"
	"net/http"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/timeutil"
	"github.com/gin-gonic/gin"
)

func splitPredictionsByMatchDay(predictions []schema.UserPredictionWithMatch, nowUTC time.Time, cutoffHoursBefore int) schema.UserPredictionsByMatchDay {
	response := schema.UserPredictionsByMatchDay{}
	for _, prediction := range predictions {
		locked, err := timeutil.IsPredictionLockedUTC(nowUTC, prediction.Match.MatchDateTimeUTC, cutoffHoursBefore)
		if err != nil || locked {
			response.CompletedPredictions = append(response.CompletedPredictions, prediction)
			continue
		}
		response.UpcomingPredictions = append(response.UpcomingPredictions, prediction)
	}

	if response.UpcomingPredictions == nil {
		response.UpcomingPredictions = []schema.UserPredictionWithMatch{}
	}
	if response.CompletedPredictions == nil {
		response.CompletedPredictions = []schema.UserPredictionWithMatch{}
	}

	return response
}

// getPredictionConfigHandler returns prediction window configuration values.
// @Summary Get prediction config
// @Tags prediction
// @Produce json
// @Success 200 {object} schema.PredictionCutoffConfig
// @Router /prediction/config [get]
func getPredictionConfigHandler(p *platform.PABApi, c *gin.Context) {
	c.JSON(http.StatusOK, schema.PredictionCutoffConfig{PredictionCutoffHoursBefore: p.GetPredictionCutoffHoursBefore()})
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

// getPlayerPredictionsByMatchDayHandler returns predictions for the authenticated user by match day.
// @Summary Get current user predictions by match day
// @Tags prediction
// @Security ApiKeyAuth
// @Produce json
// @Param match_day query int true "Match day"
// @Success 200 {object} schema.UserPredictionsByMatchDay
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /prediction/day [get]
func getPlayerPredictionsByMatchDayHandler(p *platform.PABApi, c *gin.Context) {
	user, err := GetCurrentUser(c)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		p.Logger.Debug(err)
		return
	}

	matchDay, ok := parseRequiredMatchDay(c)
	if !ok {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	preds, err := p.Driver.GetUserPredictionsByIDAndMatchDay(c.Request.Context(), user.Id, matchDay)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, splitPredictionsByMatchDay(preds, time.Now().UTC(), p.GetPredictionCutoffHoursBefore()))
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

		cutoff := p.GetPredictionCutoffHoursBefore()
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

func predictionLockedAt(nowUTC time.Time, match schema.Match, cutoffHoursBefore int) (bool, error) {
	if match.MatchDateTimeUTC.IsZero() {
		return false, errors.New("match_datetime_utc is required for prediction lock evaluation")
	}

	isLocked, err := timeutil.IsPredictionLockedUTC(nowUTC, match.MatchDateTimeUTC, cutoffHoursBefore)
	if err != nil {
		return false, err
	}

	return isLocked, nil
}
