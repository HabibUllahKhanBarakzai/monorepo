package testdata

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type ModelReply struct {
	Status  int
	Content string
	Delay   time.Duration
}

// ModelServer is an OpenAI-compatible boundary double. Journey tests still
// exercise the real HTTP model adapter; only the remote provider is replaced.
type ModelServer struct {
	t        *testing.T
	server   *httptest.Server
	mu       sync.Mutex
	replies  []ModelReply
	requests []map[string]any
}

func openModelServer(t *testing.T) *ModelServer {
	t.Helper()
	model := &ModelServer{t: t}
	model.server = httptest.NewServer(http.HandlerFunc(model.serveHTTP))
	t.Cleanup(model.server.Close)
	return model
}

func (m *ModelServer) BaseURL() string { return m.server.URL + "/v1" }

func (m *ModelServer) QueueJSON(content string) {
	m.Queue(ModelReply{Status: http.StatusOK, Content: content})
}

func (m *ModelServer) Queue(reply ModelReply) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.replies = append(m.replies, reply)
}

func (m *ModelServer) RequestCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.requests)
}

func (m *ModelServer) LatestRequest() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.requests) == 0 {
		m.t.Fatal("listing model received no request")
	}
	return m.requests[len(m.requests)-1]
}

func (m *ModelServer) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" {
		http.NotFound(w, r)
		return
	}
	var request map[string]any
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		m.t.Errorf("decode model request: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	m.mu.Lock()
	m.requests = append(m.requests, request)
	reply := ModelReply{Status: http.StatusOK, Content: `{"patches":[]}`}
	if len(m.replies) > 0 {
		reply = m.replies[0]
		m.replies = m.replies[1:]
	}
	m.mu.Unlock()
	if reply.Delay > 0 {
		time.Sleep(reply.Delay)
	}
	if reply.Status == 0 {
		reply.Status = http.StatusOK
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(reply.Status)
	if reply.Status >= 200 && reply.Status < 300 {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": reply.Content}}},
		})
		return
	}
	_, _ = w.Write([]byte(`{"error":{"message":"model unavailable"}}`))
}
