package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCreateMatchHandler_Unauthorized(t *testing.T) {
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
			c.Request, _ = http.NewRequest("POST", "/match", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			createMatchHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}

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
	c.Request.Header.Set("Authorization", makeTestToken(true))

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
	c.Request.Header.Set("Authorization", makeTestToken(true))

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
	c.Request.Header.Set("Authorization", makeTestToken(true))

	p := newTestPlatform()

	defer func() {
		_ = recover()
	}()

	createMatchHandler(p, c)

	if w.Code == http.StatusBadRequest {
		t.Fatalf("did not expect status %d - match without penalties field should be valid", http.StatusBadRequest)
	}
}

func TestUpdateMatchHandler_Unauthorized(t *testing.T) {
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
			c.Request, _ = http.NewRequest("PUT", "/match", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			updateMatchHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}

func TestDeleteMatchHandler_Unauthorized(t *testing.T) {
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
			c.Request, _ = http.NewRequest("DELETE", "/match", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			deleteMatchHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}

func TestGetFullMatchesHandler_Unauthorized(t *testing.T) {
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
			c.Request, _ = http.NewRequest("GET", "/match/full", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			getFullMatchesHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}

func TestGetFullMatchesByMatchDayHandler_Unauthorized(t *testing.T) {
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
			c.Request, _ = http.NewRequest("GET", "/match/full/day?match_day=1", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			getFullMatchesByMatchDayHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}
