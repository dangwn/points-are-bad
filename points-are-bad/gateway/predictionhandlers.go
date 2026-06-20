package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/timeutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type predictionMatrixStore interface {
	GetMatchByID(c context.Context, id string) (*schema.Match, error)
	GetMatchPredictionsByMatchID(c context.Context, matchID string) ([]schema.MatchPredictionRow, error)
}

const predictionMatrixMaxGoals = 10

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
	c.JSON(http.StatusOK, schema.PredictionCutoffConfig{
		PredictionCutoffHoursBefore: p.GetPredictionCutoffHoursBefore(),
		AcceptNewUsers:              p.GetAcceptNewUsers(),
	})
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
	user, _ := GetSessionUser(c)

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
	user, _ := GetSessionUser(c)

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

func parseRequiredMatchID(c *gin.Context) (string, bool) {
	var query struct {
		MatchID string `form:"match_id" query:"match_id"`
	}

	if err := c.BindQuery(&query); err != nil {
		return "", false
	}

	matchID := strings.TrimSpace(query.MatchID)
	if matchID == "" {
		return "", false
	}

	return matchID, true
}

func buildPredictionMatrix(match schema.Match, rows []schema.MatchPredictionRow) schema.MatchPredictionMatrix {
	payload := schema.MatchPredictionMatrix{
		MatchID:          match.Id,
		MatchDateTimeUTC: match.MatchDateTimeUTC,
		Home:             match.Home,
		Away:             match.Away,
		TotalPredictions: 0,
		Matrix:           []schema.PredictionMatrixCell{},
	}

	type scoreline struct {
		homeGoals int
		awayGoals int
	}

	buckets := map[scoreline]int{}
	for _, row := range rows {
		if row.HomeGoals == nil || row.AwayGoals == nil {
			continue
		}

		payload.TotalPredictions += 1

		if *row.HomeGoals < 0 || *row.HomeGoals > predictionMatrixMaxGoals {
			continue
		}
		if *row.AwayGoals < 0 || *row.AwayGoals > predictionMatrixMaxGoals {
			continue
		}

		key := scoreline{homeGoals: *row.HomeGoals, awayGoals: *row.AwayGoals}
		buckets[key] += 1
	}

	if payload.TotalPredictions == 0 {
		return payload
	}

	sortedScores := make([]scoreline, 0, len(buckets))
	for score := range buckets {
		sortedScores = append(sortedScores, score)
	}

	sort.Slice(sortedScores, func(i, j int) bool {
		if sortedScores[i].homeGoals != sortedScores[j].homeGoals {
			return sortedScores[i].homeGoals < sortedScores[j].homeGoals
		}
		return sortedScores[i].awayGoals < sortedScores[j].awayGoals
	})

	for _, score := range sortedScores {
		count := buckets[score]
		percentage := float64(count) * 100 / float64(payload.TotalPredictions)
		percentage = roundFloat(percentage, 2)

		payload.Matrix = append(payload.Matrix, schema.PredictionMatrixCell{
			HomeGoals:            score.homeGoals,
			AwayGoals:            score.awayGoals,
			PredictionCount:      count,
			PredictionPercentage: percentage,
		})
	}

	return payload
}

func roundFloat(value float64, precision int) float64 {
	if precision < 0 {
		return value
	}

	shift := math.Pow(10, float64(precision))
	return math.Round(value*shift) / shift
}

// getPredictionMatrixHandler returns matrix distribution for a match once predictions are locked.
// @Summary Get match prediction matrix
// @Tags prediction
// @Security ApiKeyAuth
// @Produce json
// @Param match_id query string true "Match ID"
// @Success 200 {object} schema.MatchPredictionMatrix
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 404 {string} string
// @Failure 409 {string} string
// @Failure 500 {string} string
// @Router /prediction/matrix [get]
func getPredictionMatrixHandler(p *platform.PABApi, c *gin.Context) {
	getPredictionMatrixWithDeps(p, c, p.Driver, time.Now().UTC())
}

func getPredictionMatrixWithDeps(p *platform.PABApi, c *gin.Context, store predictionMatrixStore, nowUTC time.Time) {
	matchID, ok := parseRequiredMatchID(c)
	if !ok {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	match, err := store.GetMatchByID(c.Request.Context(), matchID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	locked, err := predictionLockedAt(nowUTC, *match, p.GetPredictionCutoffHoursBefore())
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}
	if !locked {
		c.AbortWithStatus(http.StatusConflict)
		return
	}

	cacheKey := config.PredictionMatrixCacheKeyPrefix + matchID
	if cachedResponse, err := p.Redis.Get(cacheKey); err == nil {
		var payload schema.MatchPredictionMatrix
		if err := json.Unmarshal([]byte(cachedResponse), &payload); err == nil {
			c.JSON(http.StatusOK, payload)
			return
		}

		if err := p.Redis.Del(cacheKey); err != nil {
			p.Logger.Debug("Error deleting redis key: " + err.Error())
		}
	}

	rawRows, err := store.GetMatchPredictionsByMatchID(c.Request.Context(), matchID)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	payload := buildPredictionMatrix(*match, rawRows)
	c.JSON(http.StatusOK, payload)

	if marshaled, err := json.Marshal(payload); err == nil {
		if err := p.Redis.Set(cacheKey, marshaled, config.PredictionMatrixCacheExpire); err != nil {
			p.Logger.Debug("Error setting redis key:" + err.Error())
		}
	}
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
	user, _ := GetSessionUser(c)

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
