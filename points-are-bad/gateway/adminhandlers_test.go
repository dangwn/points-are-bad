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

func TestUpdatePredictionCutoffHandler_ValidPayload(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"prediction_cutoff_hours_before": 6,
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/admin/matches/cutoff", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	updatePredictionCutoffHandler(p, c)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, w.Code)
	}

	var resp schema.PredictionCutoffConfig
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not unmarshal response: %v", err)
	}
	if resp.PredictionCutoffHoursBefore != 6 {
		t.Fatalf("expected cutoff 6, got %d", resp.PredictionCutoffHoursBefore)
	}
}

func TestUpdatePredictionCutoffHandler_InvalidPayload(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"prediction_cutoff_hours_before": -1,
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/admin/matches/cutoff", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	updatePredictionCutoffHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdateNewUserAcceptanceHandler_ValidPayload(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"accept_new_users": true,
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/admin/users/acceptance", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	updateNewUserAcceptanceHandler(p, c)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected status %d, got %d", http.StatusAccepted, w.Code)
	}

	var resp schema.PredictionCutoffConfig
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not unmarshal response: %v", err)
	}
	if !resp.AcceptNewUsers {
		t.Fatal("expected accept_new_users to be true")
	}
}

func TestUpdateNewUserAcceptanceHandler_InvalidPayload(t *testing.T) {
	body := []byte(`not valid json`)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/admin/users/acceptance", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	updateNewUserAcceptanceHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
