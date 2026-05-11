package gateway

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/timeutil"
	"github.com/gin-gonic/gin"
)

const defaultMatchDay = -1
const defaultMatchTimeUTC = "00:00"

func marshalMatchInfoArray(d []schema.MatchInfo) ([]byte, error) {
	if len(d) == 0 {
		return []byte("[]"), nil
	}
	return json.Marshal(d)
}

func marshalMatchDaySelection(m schema.MatchDaySelection) ([]byte, error) {
	return json.Marshal(m)
}

// getMatchesHandler returns match fixtures in a date range.
// @Summary Get matches
// @Tags match
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Param match_day query int false "Match day"
// @Success 200 {array} schema.MatchInfo
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /match [get]
func getMatchesHandler(p *platform.PABApi, c *gin.Context) {
	dateRangeQuery := c.Request.URL.RawQuery
	dateRangeCacheKey := config.MatchCacheKeyPrefix + dateRangeQuery

	var matches []schema.MatchInfo

	if cachedRange, err := p.Redis.Get(dateRangeCacheKey); err == nil {
		if err := json.Unmarshal([]byte(cachedRange), &matches); err != nil {
			p.Redis.Del(dateRangeCacheKey)
			c.AbortWithStatus(http.StatusInternalServerError)
			p.Logger.Debug(err)
			return
		}
		p.Logger.Debug("Using match info cache")
		c.JSON(http.StatusOK, matches)
		return
	}

	var dr schema.DateRange
	if err := c.BindQuery(&dr); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	matches, err := p.Driver.GetMatchInfoInDateRange(c.Request.Context(), dr.StartDate, dr.EndDate, dr.MatchDay)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, matches)

	if m, err := marshalMatchInfoArray(matches); err == nil {
		if err := p.Redis.Set(dateRangeCacheKey, m, config.MatchCacheExpire); err != nil {
			p.Logger.Debug("Error setting redis key:" + err.Error())
		}
	}
}

// getCurrentNextMatchDayHandler returns current/next match day selection for fixtures.
// @Summary Get current or next match day
// @Tags match
// @Produce json
// @Success 200 {object} schema.MatchDaySelection
// @Failure 500 {string} string
// @Router /match/day/current-next [get]
func getCurrentNextMatchDayHandler(p *platform.PABApi, c *gin.Context) {
	nowUTC := time.Now().UTC()
	todayDate := nowUTC.Format("2006-01-02")
	cacheBucket := nowUTC.Unix() / 300
	cutoffTimeUTC := p.GetPredictionCutoffTimeUTC()
	cacheKey := config.MatchDayCurrentNextCacheKeyPrefix + todayDate + "__" + cutoffTimeUTC + "__" + strconv.FormatInt(cacheBucket, 10)

	if cachedSelection, err := p.Redis.Get(cacheKey); err == nil {
		var selection schema.MatchDaySelection
		if err := json.Unmarshal([]byte(cachedSelection), &selection); err != nil {
			p.Redis.Del(cacheKey)
			c.AbortWithStatus(http.StatusInternalServerError)
			p.Logger.Debug(err)
			return
		}
		c.JSON(http.StatusOK, selection)
		return
	}

	selection, err := p.Driver.GetMatchDaySelection(c.Request.Context(), nowUTC, cutoffTimeUTC)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, selection)

	if m, err := marshalMatchDaySelection(*selection); err == nil {
		if err := p.Redis.Set(cacheKey, m, config.MatchCacheExpire); err != nil {
			p.Logger.Debug("Error setting redis key:" + err.Error())
		}
	}
}

// createMatchHandler creates a match and prediction records.
// @Summary Create match
// @Tags match
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.MatchInfo true "Match payload"
// @Success 201 {object} schema.Match
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /match [post]
func createMatchHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var newMatch schema.MatchInfo
	if err := c.BindJSON(&newMatch); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}
	if newMatch.MatchDay == nil {
		matchDay := defaultMatchDay
		newMatch.MatchDay = &matchDay
	}
	if newMatch.MatchTimeUTC == "" {
		newMatch.MatchTimeUTC = defaultMatchTimeUTC
	}

	normalizedMatchTimeUTC, err := timeutil.NormalizeHHMM(newMatch.MatchTimeUTC)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}
	newMatch.MatchTimeUTC = normalizedMatchTimeUTC

	match, err := p.Driver.CreateMatch(c.Request.Context(), newMatch)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.PopulatePredictionsByMatchID(c.Request.Context(), match.Id); err != nil {
		p.Driver.DeleteMatchByID(c.Request.Context(), match.Id)
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusCreated, match)
}

// updateMatchHandler updates a match.
// @Summary Update match
// @Tags match
// @Security ApiKeyAuth
// @Accept json
// @Produce json
// @Param payload body schema.Match true "Updated match"
// @Success 202 {object} schema.Match
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /match [put]
func updateMatchHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var updatedMatch schema.Match
	if err := c.BindJSON(&updatedMatch); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if updatedMatch.MatchDay == nil {
		existingMatch, err := p.Driver.GetMatchByID(c.Request.Context(), updatedMatch.Id)
		if err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			p.Logger.Debug(err)
			return
		}
		updatedMatch.MatchDay = existingMatch.MatchDay
		if updatedMatch.MatchTimeUTC == "" {
			updatedMatch.MatchTimeUTC = existingMatch.MatchTimeUTC
		}
	}

	if updatedMatch.MatchTimeUTC == "" {
		updatedMatch.MatchTimeUTC = defaultMatchTimeUTC
	}

	normalizedMatchTimeUTC, err := timeutil.NormalizeHHMM(updatedMatch.MatchTimeUTC)
	if err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}
	updatedMatch.MatchTimeUTC = normalizedMatchTimeUTC

	if err := p.Driver.UpdateMatch(c.Request.Context(), updatedMatch); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusAccepted, updatedMatch)
}

// deleteMatchHandler deletes a match by ID.
// @Summary Delete match
// @Tags match
// @Security ApiKeyAuth
// @Param match_id query string true "Match ID"
// @Success 204 {string} string
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /match [delete]
func deleteMatchHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var matchID schema.MatchIdOnly
	if err := c.BindQuery(&matchID); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.DeleteMatchByID(c.Request.Context(), matchID.Id); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// getFullMatchesHandler returns full match records for admins.
// @Summary Get full matches
// @Tags match
// @Security ApiKeyAuth
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {array} schema.Match
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /match/full [get]
func getFullMatchesHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	var dr schema.DateRange
	if err := c.BindQuery(&dr); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		p.Logger.Debug(err)
		return
	}

	matches, err := p.Driver.GetMatchesInDateRange(c.Request.Context(), dr.StartDate, dr.EndDate)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, matches)
}
