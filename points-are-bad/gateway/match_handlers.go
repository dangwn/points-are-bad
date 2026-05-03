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
