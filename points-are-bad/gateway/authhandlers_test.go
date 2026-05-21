package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSendVerificationMessageHandler_WhenNewUsersDisabled_Returns403(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"phone_number": "447700900000",
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/verify", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	p := newTestPlatform()
	// acceptNewUsers defaults to false

	sendVerificationMessageHandler(p, c)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not unmarshal response: %v", err)
	}
	expected := "We are not accepting new users at this time."
	if resp["error"] != expected {
		t.Fatalf("expected error message %q, got %q", expected, resp["error"])
	}
}

func TestSendVerificationMessageHandler_WhenNewUsersEnabled_ContinuesFlow(t *testing.T) {
	body, _ := json.Marshal(map[string]string{
		"phone_number": "447700900000",
	})

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("POST", "/auth/verify", bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")

	p := newTestPlatform()
	p.SetAcceptNewUsers(true)

	// This will panic/fail on p.Driver being nil, which proves we passed the acceptance check.
	// We use recover to catch the nil pointer dereference.
	defer func() {
		_ = recover()
	}()

	sendVerificationMessageHandler(p, c)

	// If we get 403 with our specific message, the gate blocked us when it shouldn't have
	if w.Code == http.StatusForbidden {
		var resp map[string]string
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp["error"] == "We are not accepting new users at this time." {
			t.Fatal("handler blocked new users when acceptance was enabled")
		}
	}
}
