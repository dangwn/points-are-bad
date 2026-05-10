package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

const clientBufferSize = 64

type sseClient struct {
	id     int
	events chan string
}

// SSEHub manages server-sent event subscribers and broadcasts.
type SSEHub struct {
	mu         sync.Mutex
	clients    map[int]*sseClient
	nextID     int
	lastStatus any
}

// NewSSEHub creates an empty SSE hub.
func NewSSEHub() *SSEHub {
	return &SSEHub{clients: make(map[int]*sseClient)}
}

// AddClient registers and serves one SSE client connection.
func (h *SSEHub) AddClient(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	_, _ = fmt.Fprint(w, "\n")
	flusher.Flush()

	client := h.register()
	defer h.remove(client.id)

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-client.events:
			_, _ = fmt.Fprint(w, event)
			flusher.Flush()
		}
	}
}

// BroadcastStatus sends a status payload and stores it for late subscribers.
func (h *SSEHub) BroadcastStatus(data any) {
	payload, err := json.Marshal(data)
	if err != nil {
		return
	}
	event := fmt.Sprintf("event: status\ndata: %s\n\n", payload)

	h.mu.Lock()
	h.lastStatus = event
	h.mu.Unlock()

	h.send(event)
}

func (h *SSEHub) register() *sseClient {
	h.mu.Lock()
	defer h.mu.Unlock()
	client := &sseClient{id: h.nextID, events: make(chan string, clientBufferSize)}
	h.nextID++
	h.clients[client.id] = client
	if h.lastStatus != nil {
		client.events <- h.lastStatus.(string)
	}
	return client
}

func (h *SSEHub) remove(id int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, id)
}

func (h *SSEHub) send(event string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.clients {
		select {
		case c.events <- event:
		default:
		}
	}
}
