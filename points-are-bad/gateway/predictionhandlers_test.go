package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/gin-gonic/gin"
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
