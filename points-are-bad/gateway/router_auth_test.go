package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupRouterTest() *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(AttachSessionUserMiddleware())

	public := engine.Group("")
	public.GET("/prediction/config", func(c *gin.Context) { c.Status(200) })

	auth := engine.Group("", RequireAuthenticatedUserMiddleware())
	auth.GET("/auth/display", func(c *gin.Context) { c.Status(200) })

	admin := engine.Group("", RequireAdminUserMiddleware())
	admin.POST("/match", func(c *gin.Context) { c.Status(200) })

	return engine
}

func TestPublicRoute_NoToken(t *testing.T) {
	engine := setupRouterTest()

	req := httptest.NewRequest("GET", "/prediction/config", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code == http.StatusUnauthorized {
		t.Fatalf("public route should not return 401, got %d", w.Code)
	}
}

func TestAuthRoute_NoToken_Returns401(t *testing.T) {
	engine := setupRouterTest()

	req := httptest.NewRequest("GET", "/auth/display", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAuthRoute_ValidToken_Succeeds(t *testing.T) {
	engine := setupRouterTest()

	req := httptest.NewRequest("GET", "/auth/display", nil)
	req.Header.Set("Authorization", makeTestToken(false))
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code == http.StatusUnauthorized {
		t.Fatalf("auth route with valid token should not return 401, got %d", w.Code)
	}
}

func TestAdminRoute_NonAdminToken_Returns401(t *testing.T) {
	engine := setupRouterTest()

	req := httptest.NewRequest("POST", "/match", nil)
	req.Header.Set("Authorization", makeTestToken(false))
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestAdminRoute_AdminToken_Succeeds(t *testing.T) {
	engine := setupRouterTest()

	req := httptest.NewRequest("POST", "/match", nil)
	req.Header.Set("Authorization", makeTestToken(true))
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code == http.StatusUnauthorized {
		t.Fatalf("admin route with admin token should not return 401, got %d", w.Code)
	}
}
