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

func TestCreateMatchHandler_MissingDatetime(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"home":               "Arsenal",
		"away":               "Chelsea",
		"match_day":          1,
		"can_have_penalties": true,
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/match", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	createMatchHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestCreateMatchHandler_WithPenaltiesField(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"home":               "Arsenal",
		"away":               "Chelsea",
		"match_datetime_utc": "2025-06-01T15:00:00Z",
		"match_day":          1,
		"can_have_penalties": true,
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/match", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	createMatchHandler(p, c)

	if w.Code == http.StatusBadRequest {
		t.Fatalf("did not expect status %d - penalty field should be accepted", http.StatusBadRequest)
	}
}

func TestCreateMatchHandler_WithoutPenaltiesField(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"home":               "Arsenal",
		"away":               "Chelsea",
		"match_datetime_utc": "2025-06-01T15:00:00Z",
		"match_day":          1,
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/match", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	createMatchHandler(p, c)

	if w.Code == http.StatusBadRequest {
		t.Fatalf("did not expect status %d - match without penalties field should be valid", http.StatusBadRequest)
	}
}
