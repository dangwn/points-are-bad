package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestUpdatePlayerPredictionsHandler_InvalidBody(t *testing.T) {
	body := []byte(`not valid json`)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/prediction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()
	updatePlayerPredictionsHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdatePlayerPredictionsHandler_EmptyArray(t *testing.T) {
	body, _ := json.Marshal([]interface{}{})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/prediction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	updatePlayerPredictionsHandler(p, c)

	if w.Code == http.StatusUnauthorized {
		t.Fatalf("did not expect status %d with valid session user", http.StatusUnauthorized)
	}
	if w.Code == http.StatusBadRequest {
		t.Fatalf("did not expect status %d for valid empty predictions array", http.StatusBadRequest)
	}
}

func TestUpdatePlayerPredictionsHandler_WithPenaltyPrediction(t *testing.T) {
	body, _ := json.Marshal([]map[string]interface{}{
		{
			"prediction_id": "pred-1",
			"home_goals":    2,
			"away_goals":    1,
			"penalties":     true,
		},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/prediction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	updatePlayerPredictionsHandler(p, c)

	if w.Code == http.StatusUnauthorized {
		t.Fatalf("did not expect status %d with valid session user", http.StatusUnauthorized)
	}
	if w.Code == http.StatusBadRequest {
		t.Fatalf("did not expect status %d - penalties field should be accepted in prediction", http.StatusBadRequest)
	}
}

func TestUpdatePlayerPredictionsHandler_WithNullPenalties(t *testing.T) {
	body, _ := json.Marshal([]map[string]interface{}{
		{
			"prediction_id": "pred-1",
			"home_goals":    1,
			"away_goals":    0,
			"penalties":     nil,
		},
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/prediction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	updatePlayerPredictionsHandler(p, c)

	if w.Code == http.StatusBadRequest {
		t.Fatalf("did not expect status %d - null penalties should be accepted", http.StatusBadRequest)
	}
}

func TestGetPlayerPredictionsByMatchDayHandler_MissingMatchDay(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/day", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()
	getPlayerPredictionsByMatchDayHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetPredictionConfigHandler_IncludesAcceptNewUsers(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/config", nil)

	p := newTestPlatform()
	p.SetAcceptNewUsers(true)

	getPredictionConfigHandler(p, c)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not unmarshal response: %v", err)
	}

	if _, ok := resp["accept_new_users"]; !ok {
		t.Fatal("expected accept_new_users field in response")
	}
	if _, ok := resp["prediction_cutoff_hours_before"]; !ok {
		t.Fatal("expected prediction_cutoff_hours_before field in response")
	}
	if resp["accept_new_users"] != true {
		t.Fatalf("expected accept_new_users to be true, got %v", resp["accept_new_users"])
	}
}

type predictionMatrixTestStore struct {
	match      *schema.Match
	matchErr   error
	rows       []schema.MatchPredictionRow
	rowsErr    error
	matchCalls int
	rowsCalls  int
}

func (s *predictionMatrixTestStore) GetMatchByID(_ context.Context, _ string) (*schema.Match, error) {
	s.matchCalls += 1
	if s.matchErr != nil {
		return nil, s.matchErr
	}
	return s.match, nil
}

func (s *predictionMatrixTestStore) GetMatchPredictionsByMatchID(_ context.Context, _ string) ([]schema.MatchPredictionRow, error) {
	s.rowsCalls += 1
	if s.rowsErr != nil {
		return nil, s.rowsErr
	}
	return s.rows, nil
}

func TestBuildPredictionMatrix_ExcludesNullAndAggregates(t *testing.T) {
	match := schema.Match{Id: "m1", Home: "A", Away: "B", MatchDateTimeUTC: time.Now().UTC()}
	rows := []schema.MatchPredictionRow{
		{HomeGoals: intPtr(1), AwayGoals: intPtr(0)},
		{HomeGoals: intPtr(1), AwayGoals: intPtr(0)},
		{HomeGoals: intPtr(2), AwayGoals: intPtr(1)},
		{HomeGoals: nil, AwayGoals: intPtr(2)},
	}

	payload := buildPredictionMatrix(match, rows)

	if payload.TotalPredictions != 3 {
		t.Fatalf("expected total_predictions=3, got %d", payload.TotalPredictions)
	}
	if len(payload.Matrix) != 2 {
		t.Fatalf("expected 2 matrix cells, got %d", len(payload.Matrix))
	}
	if payload.Matrix[0].HomeGoals != 1 || payload.Matrix[0].AwayGoals != 0 {
		t.Fatalf("expected first sorted scoreline 1-0, got %d-%d", payload.Matrix[0].HomeGoals, payload.Matrix[0].AwayGoals)
	}
	if payload.Matrix[0].PredictionCount != 2 {
		t.Fatalf("expected count 2 for 1-0, got %d", payload.Matrix[0].PredictionCount)
	}
	if payload.Matrix[0].PredictionPercentage != 66.67 {
		t.Fatalf("expected percentage 66.67 for 1-0, got %f", payload.Matrix[0].PredictionPercentage)
	}
}

func TestBuildPredictionMatrix_IgnoresOutOfRangeScoresInGridButKeepsTotalPredictions(t *testing.T) {
	match := schema.Match{Id: "m1", Home: "A", Away: "B", MatchDateTimeUTC: time.Now().UTC()}
	rows := []schema.MatchPredictionRow{
		{HomeGoals: intPtr(1), AwayGoals: intPtr(0)},
		{HomeGoals: intPtr(10), AwayGoals: intPtr(10)},
		{HomeGoals: intPtr(11), AwayGoals: intPtr(0)},
		{HomeGoals: intPtr(0), AwayGoals: intPtr(12)},
		{HomeGoals: intPtr(-1), AwayGoals: intPtr(1)},
		{HomeGoals: nil, AwayGoals: intPtr(2)},
	}

	payload := buildPredictionMatrix(match, rows)

	if payload.TotalPredictions != 5 {
		t.Fatalf("expected total_predictions=5, got %d", payload.TotalPredictions)
	}
	if len(payload.Matrix) != 2 {
		t.Fatalf("expected 2 in-range matrix cells, got %d", len(payload.Matrix))
	}

	if payload.Matrix[0].HomeGoals != 1 || payload.Matrix[0].AwayGoals != 0 {
		t.Fatalf("expected first sorted scoreline 1-0, got %d-%d", payload.Matrix[0].HomeGoals, payload.Matrix[0].AwayGoals)
	}
	if payload.Matrix[1].HomeGoals != 10 || payload.Matrix[1].AwayGoals != 10 {
		t.Fatalf("expected second sorted scoreline 10-10, got %d-%d", payload.Matrix[1].HomeGoals, payload.Matrix[1].AwayGoals)
	}

	if payload.Matrix[0].PredictionPercentage != 20 {
		t.Fatalf("expected percentage 20 for 1-0, got %f", payload.Matrix[0].PredictionPercentage)
	}
	if payload.Matrix[1].PredictionPercentage != 20 {
		t.Fatalf("expected percentage 20 for 10-10, got %f", payload.Matrix[1].PredictionPercentage)
	}
}

func TestGetPredictionMatrixHandler_MissingMatchID(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/matrix", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()
	store := &predictionMatrixTestStore{}
	getPredictionMatrixWithDeps(p, c, store, time.Now().UTC())

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestGetPredictionMatrixHandler_UnknownMatch(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/matrix?match_id=missing", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()
	store := &predictionMatrixTestStore{matchErr: gorm.ErrRecordNotFound}
	getPredictionMatrixWithDeps(p, c, store, time.Now().UTC())

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestGetPredictionMatrixHandler_UnlockedMatch(t *testing.T) {
	nowUTC := time.Now().UTC()
	match := &schema.Match{Id: "m1", Home: "A", Away: "B", MatchDateTimeUTC: nowUTC.Add(6 * time.Hour)}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/matrix?match_id=m1", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()
	p.SetPredictionCutoffHoursBefore(4)
	store := &predictionMatrixTestStore{match: match}
	getPredictionMatrixWithDeps(p, c, store, nowUTC)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, w.Code)
	}
}

func TestGetPredictionMatrixHandler_CacheHitBypassesStoreRows(t *testing.T) {
	nowUTC := time.Now().UTC()
	match := &schema.Match{Id: "m1", Home: "A", Away: "B", MatchDateTimeUTC: nowUTC.Add(30 * time.Minute)}
	cached := schema.MatchPredictionMatrix{
		MatchID:          "m1",
		MatchDateTimeUTC: match.MatchDateTimeUTC,
		Home:             "A",
		Away:             "B",
		TotalPredictions: 2,
		Matrix: []schema.PredictionMatrixCell{{
			HomeGoals:            1,
			AwayGoals:            0,
			PredictionCount:      2,
			PredictionPercentage: 100,
		}},
	}
	marshaled, _ := json.Marshal(cached)

	p := newTestPlatform()
	p.SetPredictionCutoffHoursBefore(4)
	_ = p.Redis.Set(config.PredictionMatrixCacheKeyPrefix+"m1", marshaled, config.PredictionMatrixCacheExpire)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/matrix?match_id=m1", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	store := &predictionMatrixTestStore{match: match}
	getPredictionMatrixWithDeps(p, c, store, nowUTC)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if store.rowsCalls != 0 {
		t.Fatalf("expected no row fetch on cache hit, got %d calls", store.rowsCalls)
	}
}

func TestGetPredictionMatrixHandler_CacheMissComputesAndStores(t *testing.T) {
	nowUTC := time.Now().UTC()
	match := &schema.Match{Id: "m1", Home: "A", Away: "B", MatchDateTimeUTC: nowUTC.Add(30 * time.Minute)}
	rows := []schema.MatchPredictionRow{{HomeGoals: intPtr(1), AwayGoals: intPtr(0)}}

	p := newTestPlatform()
	p.SetPredictionCutoffHoursBefore(4)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/matrix?match_id=m1", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	store := &predictionMatrixTestStore{match: match, rows: rows}
	getPredictionMatrixWithDeps(p, c, store, nowUTC)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if store.rowsCalls != 1 {
		t.Fatalf("expected one row fetch on cache miss, got %d", store.rowsCalls)
	}
	if _, err := p.Redis.Get(config.PredictionMatrixCacheKeyPrefix + "m1"); err != nil {
		t.Fatalf("expected cache key to be written, got error: %v", err)
	}
}

func TestGetPredictionMatrixHandler_CorruptCacheRecomputes(t *testing.T) {
	nowUTC := time.Now().UTC()
	match := &schema.Match{Id: "m1", Home: "A", Away: "B", MatchDateTimeUTC: nowUTC.Add(30 * time.Minute)}
	rows := []schema.MatchPredictionRow{{HomeGoals: intPtr(2), AwayGoals: intPtr(1)}}

	p := newTestPlatform()
	p.SetPredictionCutoffHoursBefore(4)
	_ = p.Redis.Set(config.PredictionMatrixCacheKeyPrefix+"m1", []byte("{"), config.PredictionMatrixCacheExpire)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/matrix?match_id=m1", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	store := &predictionMatrixTestStore{match: match, rows: rows}
	getPredictionMatrixWithDeps(p, c, store, nowUTC)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, w.Code)
	}
	if store.rowsCalls != 1 {
		t.Fatalf("expected one row fetch after corrupt cache, got %d", store.rowsCalls)
	}
}

func TestGetPredictionMatrixHandler_StoreError(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/matrix?match_id=m1", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: false})

	p := newTestPlatform()
	store := &predictionMatrixTestStore{matchErr: errors.New("db is down")}
	getPredictionMatrixWithDeps(p, c, store, time.Now().UTC())

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func intPtr(v int) *int {
	return &v
}
