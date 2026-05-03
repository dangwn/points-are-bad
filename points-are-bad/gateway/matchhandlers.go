package gateway

import (
	"encoding/json"
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

func marshalMatchInfoArray(d []schema.MatchInfo) ([]byte, error) {
	if len(d) == 0 {
		return []byte("[]"), nil
	}
	return json.Marshal(d)
}

// getMatchesHandler returns match fixtures in a date range.
// @Summary Get matches
// @Tags match
// @Produce json
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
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

	matches, err := p.Driver.GetMatchInfoInDateRange(dr.StartDate, dr.EndDate)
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

	match, err := p.Driver.CreateMatch(newMatch)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	if err := p.Driver.PopulatePredictionsByMatchId(match.Id); err != nil {
		p.Driver.DeleteMatchById(match.Id)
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

	if err := p.Driver.UpdateMatch(updatedMatch); err != nil {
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

	if err := p.Driver.DeleteMatchById(matchID.Id); err != nil {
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

	matches, err := p.Driver.GetMatchesInDateRange(dr.StartDate, dr.EndDate)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, matches)
}
