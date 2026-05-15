package gateway

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
	"github.com/gin-gonic/gin"
)

func TestAttachSessionUserMiddleware_ValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(AttachSessionUserMiddleware())

	var got schema.SessionUser
	var ok bool
	engine.GET("/test", func(c *gin.Context) {
		got, ok = GetSessionUser(c)
		c.Status(200)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", makeTestToken(true))
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if !ok {
		t.Fatal("expected session user to be present")
	}
	if got.Id != "test-user-id" {
		t.Fatalf("expected Id %q, got %q", "test-user-id", got.Id)
	}
	if got.Username != "testuser" {
		t.Fatalf("expected Username %q, got %q", "testuser", got.Username)
	}
	if !got.IsAdmin {
		t.Fatal("expected IsAdmin to be true")
	}
}

func TestAttachSessionUserMiddleware_MissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(AttachSessionUserMiddleware())

	var ok bool
	engine.GET("/test", func(c *gin.Context) {
		_, ok = GetSessionUser(c)
		c.Status(200)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if ok {
		t.Fatal("expected no session user when token is missing")
	}
	if w.Code != 200 {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestAttachSessionUserMiddleware_InvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(AttachSessionUserMiddleware())

	var ok bool
	engine.GET("/test", func(c *gin.Context) {
		_, ok = GetSessionUser(c)
		c.Status(200)
	})

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "not-a-valid-jwt")
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if ok {
		t.Fatal("expected no session user when token is invalid")
	}
	if w.Code != 200 {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestRequireAuthenticatedUserMiddleware_UserPresent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		SetSessionUser(c, &schema.SessionUser{Id: "u1", Username: "user1", IsAdmin: false})
		c.Next()
	})
	engine.Use(RequireAuthenticatedUserMiddleware())
	engine.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestRequireAuthenticatedUserMiddleware_UserMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(RequireAuthenticatedUserMiddleware())
	engine.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestRequireAdminUserMiddleware_AdminPresent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		SetSessionUser(c, &schema.SessionUser{Id: "a1", Username: "admin1", IsAdmin: true})
		c.Next()
	})
	engine.Use(RequireAdminUserMiddleware())
	engine.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestRequireAdminUserMiddleware_NonAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(func(c *gin.Context) {
		SetSessionUser(c, &schema.SessionUser{Id: "u1", Username: "user1", IsAdmin: false})
		c.Next()
	})
	engine.Use(RequireAdminUserMiddleware())
	engine.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestRequireAdminUserMiddleware_UserMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(RequireAdminUserMiddleware())
	engine.GET("/test", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, w.Code)
	}
}

func TestGetSessionUser_ReturnsExpectedFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/", nil)

	input := &schema.SessionUser{Id: "uid-123", Username: "alice", IsAdmin: true}
	SetSessionUser(c, input)

	got, ok := GetSessionUser(c)
	if !ok {
		t.Fatal("expected ok=true")
	}
	if got.Id != input.Id {
		t.Fatalf("expected Id %q, got %q", input.Id, got.Id)
	}
	if got.Username != input.Username {
		t.Fatalf("expected Username %q, got %q", input.Username, got.Username)
	}
	if got.IsAdmin != input.IsAdmin {
		t.Fatalf("expected IsAdmin %v, got %v", input.IsAdmin, got.IsAdmin)
	}
}

func TestGetSessionUser_AbsentUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/", nil)

	_, ok := GetSessionUser(c)
	if ok {
		t.Fatal("expected ok=false on fresh context")
	}
}

func TestGetSessionUser_Immutability(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/", nil)

	SetSessionUser(c, &schema.SessionUser{Id: "uid-1", Username: "bob", IsAdmin: false})

	got, _ := GetSessionUser(c)
	got.Username = "modified"
	got.IsAdmin = true

	stored, ok := GetSessionUser(c)
	if !ok {
		t.Fatal("expected ok=true")
	}
	if stored.Username != "bob" {
		t.Fatalf("expected stored Username %q, got %q", "bob", stored.Username)
	}
	if stored.IsAdmin != false {
		t.Fatal("expected stored IsAdmin to remain false")
	}
}
