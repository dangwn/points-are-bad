package gateway

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/gin-gonic/gin"
)

const defaultMatchDay = -1

func marshalMatchInfoArray(d []schema.MatchInfo) ([]byte, error) {
	if len(d) == 0 {
		return []byte("[]"), nil
	}
	return json.Marshal(d)
}

func marshalMatchDaySelection(m schema.MatchDaySelection) ([]byte, error) {
	return json.Marshal(m)
}

func parseRequiredMatchDay(c *gin.Context) (int, bool) {
	var query struct {
		MatchDay *int `form:"match_day" query:"match_day"`
	}

	if err := c.BindQuery(&query); err != nil {
		return 0, false
	}
	if query.MatchDay == nil || *query.MatchDay < 0 {
		return 0, false
	}

	return *query.MatchDay, true
}

func getMatchDayValue(matchDay *int) int {
	if matchDay == nil {
		return defaultMatchDay
	}

	return *matchDay
}

func getMatchesByDayCacheKey(matchDay int) string {
	return config.MatchCacheMatchesByDayKeyPrefix + strconv.Itoa(matchDay)
}

func getAdminMatchesByDayCacheKey(matchDay int) string {
	return config.MatchCacheAdminMatchesByDayPrefix + strconv.Itoa(matchDay)
}

func deleteCacheKeyIfPresent(p *platform.PABApi, key string) {
	if _, err := p.Redis.Get(key); err != nil {
		return
	}

	if err := p.Redis.Del(key); err != nil {
		p.Logger.Debug("Error deleting redis key: " + err.Error())
	}
}

func invalidateMatchDayCaches(p *platform.PABApi, matchDays ...int) {
	keys := []string{config.MatchCacheAllMatchDaysKey}
	for _, matchDay := range matchDays {
		if matchDay < 0 {
			continue
		}
		keys = append(keys, getMatchesByDayCacheKey(matchDay), getAdminMatchesByDayCacheKey(matchDay))
	}

	seen := map[string]bool{}
	for _, key := range keys {
		if seen[key] {
			continue
		}
		seen[key] = true
		deleteCacheKeyIfPresent(p, key)
	}
}

func splitMatchDayMatches(matches []schema.MatchInfo, nowUTC time.Time) schema.MatchDayMatches {
	response := schema.MatchDayMatches{}
	for _, match := range matches {
		if match.MatchDateTimeUTC.After(nowUTC) {
			response.UpcomingMatches = append(response.UpcomingMatches, match)
			continue
		}
		response.CompletedMatches = append(response.CompletedMatches, match)
	}

	if response.UpcomingMatches == nil {
		response.UpcomingMatches = []schema.MatchInfo{}
	}
	if response.CompletedMatches == nil {
		response.CompletedMatches = []schema.MatchInfo{}
	}

	return response
}

func buildAllMatchDays(matches []schema.MatchInfo, nowUTC time.Time) schema.AllMatchDays {
	response := schema.AllMatchDays{
		CompleteMatchDays: []int{},
		UpcomingMatchDays: []int{},
	}

	type matchDayStatus struct {
		hasUpcoming bool
	}

	orderedMatchDays := []int{}
	statusByDay := map[int]matchDayStatus{}

	for _, match := range matches {
		if match.MatchDay == nil {
			continue
		}

		matchDay := *match.MatchDay
		if matchDay < 0 {
			continue
		}

		status, exists := statusByDay[matchDay]
		if !exists {
			orderedMatchDays = append(orderedMatchDays, matchDay)
		}

		if match.MatchDateTimeUTC.After(nowUTC) {
			status.hasUpcoming = true
		}

		statusByDay[matchDay] = status
	}

	for _, matchDay := range orderedMatchDays {
		if statusByDay[matchDay].hasUpcoming {
			response.UpcomingMatchDays = append(response.UpcomingMatchDays, matchDay)
			continue
		}
		response.CompleteMatchDays = append(response.CompleteMatchDays, matchDay)
	}

	return response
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
	cutoffHours := p.GetPredictionCutoffHoursBefore()
	cacheKey := config.MatchDayCurrentNextCacheKeyPrefix + todayDate + "__" + strconv.Itoa(cutoffHours) + "__" + strconv.FormatInt(cacheBucket, 10)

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

	selection, err := p.Driver.GetMatchDaySelection(c.Request.Context(), nowUTC, cutoffHours)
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

// getAllMatchDaysHandler returns complete and upcoming match day numbers.
// @Summary Get all match day groups
// @Tags match
// @Produce json
// @Success 200 {object} schema.AllMatchDays
// @Failure 500 {string} string
// @Router /match/day/all [get]
func getAllMatchDaysHandler(p *platform.PABApi, c *gin.Context) {
	if cachedResponse, err := p.Redis.Get(config.MatchCacheAllMatchDaysKey); err == nil {
		var payload schema.AllMatchDays
		if err := json.Unmarshal([]byte(cachedResponse), &payload); err != nil {
			deleteCacheKeyIfPresent(p, config.MatchCacheAllMatchDaysKey)
			c.AbortWithStatus(http.StatusInternalServerError)
			p.Logger.Debug(err)
			return
		}

		c.JSON(http.StatusOK, payload)
		return
	}

	matches, err := p.Driver.GetAllMatchInfoByMatchDay(c.Request.Context())
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	payload := buildAllMatchDays(matches, time.Now().UTC())
	c.JSON(http.StatusOK, payload)

	if marshaled, err := json.Marshal(payload); err == nil {
		if err := p.Redis.Set(config.MatchCacheAllMatchDaysKey, marshaled, config.MatchCacheExpire); err != nil {
			p.Logger.Debug("Error setting redis key:" + err.Error())
		}
	}
}

// getMatchesByMatchDayHandler returns completed/upcoming fixtures for one match day.
// @Summary Get match-day fixtures
// @Tags match
// @Produce json
// @Param match_day query int true "Match day"
// @Success 200 {object} schema.MatchDayMatches
// @Failure 400 {string} string
// @Failure 500 {string} string
// @Router /match/day [get]
func getMatchesByMatchDayHandler(p *platform.PABApi, c *gin.Context) {
	matchDay, ok := parseRequiredMatchDay(c)
	if !ok {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	cacheKey := getMatchesByDayCacheKey(matchDay)
	if cachedResponse, err := p.Redis.Get(cacheKey); err == nil {
		var payload schema.MatchDayMatches
		if err := json.Unmarshal([]byte(cachedResponse), &payload); err != nil {
			deleteCacheKeyIfPresent(p, cacheKey)
			c.AbortWithStatus(http.StatusInternalServerError)
			p.Logger.Debug(err)
			return
		}

		c.JSON(http.StatusOK, payload)
		return
	}

	matches, err := p.Driver.GetMatchInfoByMatchDay(c.Request.Context(), matchDay)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	payload := splitMatchDayMatches(matches, time.Now().UTC())
	c.JSON(http.StatusOK, payload)

	if marshaled, err := json.Marshal(payload); err == nil {
		if err := p.Redis.Set(cacheKey, marshaled, config.MatchCacheExpire); err != nil {
			p.Logger.Debug("Error setting redis key:" + err.Error())
		}
	}
}

// getFullMatchesByMatchDayHandler returns full match records for one match day.
// @Summary Get full matches by match day
// @Tags match
// @Security ApiKeyAuth
// @Produce json
// @Param match_day query int true "Match day"
// @Success 200 {array} schema.Match
// @Failure 400 {string} string
// @Failure 401 {string} string
// @Failure 500 {string} string
// @Router /match/full/day [get]
func getFullMatchesByMatchDayHandler(p *platform.PABApi, c *gin.Context) {
	if !IsCurrentUserAdmin(c) {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}

	matchDay, ok := parseRequiredMatchDay(c)
	if !ok {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	cacheKey := getAdminMatchesByDayCacheKey(matchDay)
	if cachedResponse, err := p.Redis.Get(cacheKey); err == nil {
		var payload []schema.Match
		if err := json.Unmarshal([]byte(cachedResponse), &payload); err != nil {
			deleteCacheKeyIfPresent(p, cacheKey)
			c.AbortWithStatus(http.StatusInternalServerError)
			p.Logger.Debug(err)
			return
		}

		c.JSON(http.StatusOK, payload)
		return
	}

	matches, err := p.Driver.GetMatchesByMatchDay(c.Request.Context(), matchDay)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	c.JSON(http.StatusOK, matches)

	if marshaled, err := json.Marshal(matches); err == nil {
		if err := p.Redis.Set(cacheKey, marshaled, config.MatchCacheExpire); err != nil {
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
	if newMatch.MatchDateTimeUTC.IsZero() {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	newMatch.MatchDateTimeUTC = newMatch.MatchDateTimeUTC.UTC()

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

	invalidateMatchDayCaches(p, getMatchDayValue(match.MatchDay))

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

	existingMatch, err := p.Driver.GetMatchByID(c.Request.Context(), updatedMatch.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}
	oldMatchDay := getMatchDayValue(existingMatch.MatchDay)

	if updatedMatch.MatchDay == nil {
		updatedMatch.MatchDay = existingMatch.MatchDay
	}
	if updatedMatch.MatchDateTimeUTC.IsZero() {
		updatedMatch.MatchDateTimeUTC = existingMatch.MatchDateTimeUTC
	}

	if updatedMatch.MatchDateTimeUTC.IsZero() {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}
	if updatedMatch.MatchDay == nil {
		matchDay := defaultMatchDay
		updatedMatch.MatchDay = &matchDay
	}

	updatedMatch.MatchDateTimeUTC = updatedMatch.MatchDateTimeUTC.UTC()

	if err := p.Driver.UpdateMatch(c.Request.Context(), updatedMatch); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	invalidateMatchDayCaches(p, oldMatchDay, getMatchDayValue(updatedMatch.MatchDay))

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

	existingMatch, err := p.Driver.GetMatchByID(c.Request.Context(), matchID.Id)
	if err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}
	matchDay := getMatchDayValue(existingMatch.MatchDay)

	if err := p.Driver.DeleteMatchByID(c.Request.Context(), matchID.Id); err != nil {
		c.AbortWithStatus(http.StatusInternalServerError)
		p.Logger.Debug(err)
		return
	}

	invalidateMatchDayCaches(p, matchDay)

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
