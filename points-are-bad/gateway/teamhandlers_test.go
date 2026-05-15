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
	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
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
	p := &platform.PABApi{
		Logger: logging.NewLogger(),
		Redis:  redis.NewLocalClient(),
	}
	p.InitGlobalState()
	return p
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
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	createTeamHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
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
			SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

			p := newTestPlatform()
			updateTeamHandler(p, c)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

func TestDeleteTeamHandler_MissingTeamID(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("DELETE", "/admin/teams", nil)
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	deleteTeamHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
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
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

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
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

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
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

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
	SetSessionUser(c, &schema.SessionUser{Id: "test-user-id", Username: "testuser", IsAdmin: true})

	p := newTestPlatform()
	uploadTeamsHandler(p, c)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
