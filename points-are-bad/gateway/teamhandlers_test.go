package gateway

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dangwn/points-are-bad/points-are-bad/config"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func makeTestToken(isAdmin bool) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      "test-user-id",
		"is_admin": isAdmin,
		"username": "testuser",
		"exp":      time.Now().Add(time.Hour).Unix(),
	})
	signed, _ := token.SignedString(config.AccessTokenSecret)
	return signed
}

func newTestPlatform() *platform.PABApi {
	// We build a minimal PABApi with only a logger so handlers that don't
	// hit the DB can be exercised for auth/validation checks.
	return &platform.PABApi{
		Logger: logging.NewLogger(),
	}
}

func TestGetTeamsHandler_Unauthorized(t *testing.T) {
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
			c.Request, _ = http.NewRequest("GET", "/admin/teams", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			getTeamsHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}

func TestCreateTeamHandler_Unauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/admin/teams", nil)

	p := newTestPlatform()
	createTeamHandler(p, c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestCreateTeamHandler_EmptyTeamName(t *testing.T) {
	body, _ := json.Marshal(map[string]interface{}{
		"team_name":    "",
		"atk_strength": 1.0,
		"def_strength": 1.0,
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/admin/teams", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.Header.Set("Authorization", makeTestToken(true))

	p := newTestPlatform()
	createTeamHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUpdateTeamHandler_Unauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("PUT", "/admin/teams", nil)

	p := newTestPlatform()
	updateTeamHandler(p, c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestUpdateTeamHandler_MissingFields(t *testing.T) {
	tests := []struct {
		name string
		body map[string]interface{}
	}{
		{"missing team_id", map[string]interface{}{"team_id": "", "team_name": "Arsenal", "atk_strength": 1.0, "def_strength": 1.0}},
		{"missing team_name", map[string]interface{}{"team_id": "some-id", "team_name": "", "atk_strength": 1.0, "def_strength": 1.0}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(tc.body)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("PUT", "/admin/teams", bytes.NewReader(body))
			c.Request.Header.Set("Content-Type", "application/json")
			c.Request.Header.Set("Authorization", makeTestToken(true))

			p := newTestPlatform()
			updateTeamHandler(p, c)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestDeleteTeamHandler_Unauthorized(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("DELETE", "/admin/teams", nil)

	p := newTestPlatform()
	deleteTeamHandler(p, c)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestDeleteTeamHandler_MissingTeamID(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("DELETE", "/admin/teams", nil)
	c.Request.Header.Set("Authorization", makeTestToken(true))

	p := newTestPlatform()
	deleteTeamHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUploadTeamsHandler_Unauthorized(t *testing.T) {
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
			c.Request, _ = http.NewRequest("POST", "/admin/teams/upload", nil)
			if tc.token != "" {
				c.Request.Header.Set("Authorization", tc.token)
			}

			p := newTestPlatform()
			uploadTeamsHandler(p, c)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
			}
		})
	}
}

func TestUploadTeamsHandler_NoFile(t *testing.T) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.Close()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/admin/teams/upload", body)
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request.Header.Set("Authorization", makeTestToken(true))

	p := newTestPlatform()
	uploadTeamsHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUploadTeamsHandler_InvalidCSVHeader(t *testing.T) {
	csvContent := "wrong,header,columns\nfoo,1.0,2.0\n"

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "teams.csv")
	_, _ = part.Write([]byte(csvContent))
	_ = writer.Close()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/admin/teams/upload", body)
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request.Header.Set("Authorization", makeTestToken(true))

	p := newTestPlatform()
	uploadTeamsHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUploadTeamsHandler_EmptyCSV(t *testing.T) {
	csvContent := "team_name,atk_strength,def_strength\n"

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "teams.csv")
	_, _ = part.Write([]byte(csvContent))
	_ = writer.Close()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/admin/teams/upload", body)
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request.Header.Set("Authorization", makeTestToken(true))

	p := newTestPlatform()
	uploadTeamsHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUploadTeamsHandler_InvalidRows(t *testing.T) {
	csvContent := "team_name,atk_strength,def_strength\n,1.0,2.0\nTeam,-1.0,2.0\n"

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("file", "teams.csv")
	_, _ = part.Write([]byte(csvContent))
	_ = writer.Close()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/admin/teams/upload", body)
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request.Header.Set("Authorization", makeTestToken(true))

	p := newTestPlatform()
	uploadTeamsHandler(p, c)

	// All rows invalid -> 400
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
