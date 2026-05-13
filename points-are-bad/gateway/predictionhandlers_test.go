package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestUpdatePlayerPredictionsHandler_Unauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/prediction", nil)

	p := newTestPlatform()
	updatePlayerPredictionsHandler(p, c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestUpdatePlayerPredictionsHandler_InvalidBody(t *testing.T) {
	body := []byte(`not valid json`)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/prediction", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Header.Set("Authorization", makeTestToken(false))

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
	c.Request.Header.Set("Authorization", makeTestToken(false))

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	updatePlayerPredictionsHandler(p, c)

	// Empty predictions array should still go through to DB update (which will 500 without DB).
	// Key thing: it should NOT return 400 or 401.
	if w.Code == http.StatusUnauthorized {
		t.Fatalf("did not expect status %d with valid token", http.StatusUnauthorized)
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
	c.Request.Header.Set("Authorization", makeTestToken(false))

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	updatePlayerPredictionsHandler(p, c)

	// With a valid token and valid JSON including penalties field, we expect the request
	// to pass auth and validation. Without a DB it will panic or 500, but NOT 400 or 401.
	if w.Code == http.StatusUnauthorized {
		t.Fatalf("did not expect status %d with valid token", http.StatusUnauthorized)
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
	c.Request.Header.Set("Authorization", makeTestToken(false))

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	updatePlayerPredictionsHandler(p, c)

	// Null penalties is valid - user hasn't made a penalty prediction yet.
	if w.Code == http.StatusBadRequest {
		t.Fatalf("did not expect status %d - null penalties should be accepted", http.StatusBadRequest)
	}
}

func TestGetPlayerPredictionsHandler_Unauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction", nil)

	p := newTestPlatform()
	getPlayerPredictionsHandler(p, c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestGetPlayerPredictionsByMatchDayHandler_Unauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/day?match_day=1", nil)

	p := newTestPlatform()
	getPlayerPredictionsByMatchDayHandler(p, c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestGetPlayerPredictionsByMatchDayHandler_MissingMatchDay(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/prediction/day", nil)
	c.Request.Header.Set("Authorization", makeTestToken(false))

	p := newTestPlatform()
	getPlayerPredictionsByMatchDayHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCalculatePointsHandler_Unauthorized(t *testing.T) {
	tests := []struct {
		name  string
		token string
	}{
		{"no token", ""},
		{"non-admin token", makeTestToken(false)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("POST", "/points/calculate", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			calculatePointsHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}
