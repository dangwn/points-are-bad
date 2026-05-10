package web

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"

	sheepio "github.com/dangwn/points-are-bad/sheep/io"
)

//go:embed static
var staticFiles embed.FS

// Controller defines control-plane behavior needed by HTTP handlers.
type Controller interface {
	IsAuthenticated() bool
	Status() sheepio.Status
	PairCode(ctx context.Context, phone string) (string, int, error)
	ResetAuth(ctx context.Context) error
}

type controller struct {
	client *sheepio.Client
}

func (c controller) IsAuthenticated() bool {
	return c.client.IsAuthenticated()
}

func (c controller) Status() sheepio.Status {
	return c.client.Status()
}

func (c controller) PairCode(ctx context.Context, phone string) (string, int, error) {
	return c.client.PairCode(ctx, phone)
}

func (c controller) ResetAuth(ctx context.Context) error {
	return c.client.ResetAuth(ctx)
}

// NewHandler creates the HTTP surface for health, control API, SSE, and static UI.
func NewHandler(ctl Controller, hub *SSEHub) http.Handler {
	staticFS, _ := fs.Sub(staticFiles, "static")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthHandler(ctl))
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		hub.AddClient(w, r)
	})
	mux.HandleFunc("GET /api/status", statusHandler(ctl, hub))
	mux.HandleFunc("POST /api/pair-code", pairCodeHandler(ctl, hub))
	mux.HandleFunc("POST /api/reset", resetHandler(ctl, hub))
	mux.Handle("/", http.FileServer(http.FS(staticFS)))

	return mux
}

// NewHandlerFromClient creates handlers using a sheep IO client.
func NewHandlerFromClient(client *sheepio.Client, hub *SSEHub) http.Handler {
	return NewHandler(controller{client: client}, hub)
}

func healthHandler(ctl Controller) http.HandlerFunc {
	type health struct {
		OK bool `json:"ok"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		ok := ctl.IsAuthenticated()
		status := http.StatusServiceUnavailable
		if ok {
			status = http.StatusOK
		}
		writeJSON(w, status, health{OK: ok})
	}
}

func statusHandler(ctl Controller, hub *SSEHub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := ctl.Status()
		hub.BroadcastStatus(status)
		writeJSON(w, http.StatusOK, status)
	}
}

func pairCodeHandler(ctl Controller, hub *SSEHub) http.HandlerFunc {
	type request struct {
		Phone string `json:"phone"`
	}
	type response struct {
		PairCode        string `json:"pair_code"`
		ExpiresInSecond int    `json:"expires_in_seconds"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		code, ttl, err := ctl.PairCode(r.Context(), req.Phone)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}

		status := ctl.Status()
		hub.BroadcastStatus(status)
		writeJSON(w, http.StatusOK, response{PairCode: code, ExpiresInSecond: ttl})
	}
}

func resetHandler(ctl Controller, hub *SSEHub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := ctl.ResetAuth(r.Context()); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		status := ctl.Status()
		hub.BroadcastStatus(status)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
