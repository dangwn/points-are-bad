package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sheepio "github.com/dangwn/points-are-bad/sheep/io"
)

type fakeController struct {
	status     sheepio.Status
	pairCode   string
	pairTTL    int
	pairErr    error
	resetErr   error
	authed     bool
	resetCalls int
}

func (f *fakeController) IsAuthenticated() bool  { return f.authed }
func (f *fakeController) Status() sheepio.Status { return f.status }
func (f *fakeController) PairCode(ctx context.Context, phone string) (string, int, error) {
	if f.pairErr != nil {
		return "", 0, f.pairErr
	}
	return f.pairCode, f.pairTTL, nil
}
func (f *fakeController) ResetAuth(ctx context.Context) error {
	f.resetCalls++
	return f.resetErr
}

func TestStatusHandler(t *testing.T) {
	t.Parallel()

	hub := NewSSEHub()
	ctl := &fakeController{status: sheepio.Status{State: sheepio.StatusPairingReady, Reason: sheepio.StatusPairingReady}}
	h := NewHandler(ctl, hub)

	req := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}

	var got sheepio.Status
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode status response: %v", err)
	}
	if got.State != sheepio.StatusPairingReady {
		t.Fatalf("unexpected state %q", got.State)
	}
}

func TestPairCodeValidation(t *testing.T) {
	t.Parallel()

	hub := NewSSEHub()
	ctl := &fakeController{}
	h := NewHandler(ctl, hub)

	req := httptest.NewRequest(http.MethodPost, "/api/pair-code", bytes.NewBufferString("not-json"))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", rr.Code)
	}
}

func TestPairCodeSuccess(t *testing.T) {
	t.Parallel()

	hub := NewSSEHub()
	ctl := &fakeController{pairCode: "ABC-123", pairTTL: 150, status: sheepio.Status{State: sheepio.StatusPairCodeAvailable}}
	h := NewHandler(ctl, hub)

	body := bytes.NewBufferString(`{"phone":"15551234567"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/pair-code", body)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}

	var got map[string]any
	if err := json.NewDecoder(rr.Body).Decode(&got); err != nil {
		t.Fatalf("decode pair code response: %v", err)
	}
	if got["pair_code"] != "ABC-123" {
		t.Fatalf("unexpected pair code %v", got["pair_code"])
	}
}

func TestResetTriggersResetPath(t *testing.T) {
	t.Parallel()

	hub := NewSSEHub()
	ctl := &fakeController{status: sheepio.Status{State: sheepio.StatusAuthResetRequested}}
	h := NewHandler(ctl, hub)

	req := httptest.NewRequest(http.MethodPost, "/api/reset", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rr.Code)
	}
	if ctl.resetCalls != 1 {
		t.Fatalf("expected reset to be called once, got %d", ctl.resetCalls)
	}
}

func TestPairCodeError(t *testing.T) {
	t.Parallel()

	hub := NewSSEHub()
	ctl := &fakeController{pairErr: errors.New("bad phone")}
	h := NewHandler(ctl, hub)

	body := bytes.NewBufferString(`{"phone":"x"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/pair-code", body)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", rr.Code)
	}
}
