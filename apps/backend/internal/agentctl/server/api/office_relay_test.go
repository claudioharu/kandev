package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kandev/kandev/internal/agentctl/server/config"
	"github.com/kandev/kandev/internal/agentctl/server/process"
	"github.com/kandev/kandev/internal/common/officerelay"
	mcpserver "github.com/kandev/kandev/internal/mcp/server"
	ws "github.com/kandev/kandev/pkg/websocket"
)

func newOfficeRelayTestServer(t *testing.T, enabled bool) *httptest.Server {
	t.Helper()
	log := newTestLogger()
	cfg := &config.InstanceConfig{WorkDir: t.TempDir(), OfficeAPIRelay: enabled}
	backend := mcpserver.NewChannelBackendClient(log)
	t.Cleanup(backend.Close)
	server := httptest.NewServer(NewServer(cfg, process.NewManager(cfg, log), nil, backend, log).router)
	t.Cleanup(server.Close)
	return server
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.5
func TestOfficeRelayCarriesRequestOverAgentStream(t *testing.T) {
	server := newOfficeRelayTestServer(t, true)
	conn := dialTestWS(t, server)
	got := make(chan officerelay.Request, 1)
	go func() {
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		var msg ws.Message
		if conn.ReadJSON(&msg) != nil || msg.Action != officerelay.Action {
			close(got)
			return
		}
		var relayed officerelay.Request
		_ = json.Unmarshal(msg.Payload, &relayed)
		got <- relayed
		resp, _ := ws.NewResponse(msg.ID, msg.Action, officerelay.Response{
			Status: http.StatusConflict, ContentType: "application/json", Body: []byte(`{"error":"busy"}`),
		})
		_ = conn.WriteJSON(resp)
	}()

	req, _ := http.NewRequest(http.MethodPost, server.URL+"/office-relay/api/v1/office/runtime/tasks?x=1", strings.NewReader(`{"a":1}`))
	req.Header.Set("Authorization", "Bearer run-token")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Kandev-Run-Id", "run-1")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusConflict || string(body) != `{"error":"busy"}` {
		t.Fatalf("response = %d %q", resp.StatusCode, body)
	}
	relayed, ok := <-got
	if !ok || relayed.Method != http.MethodPost || relayed.Path != "/api/v1/office/runtime/tasks" || relayed.Query != "x=1" ||
		relayed.Authorization != "Bearer run-token" || relayed.RunID != "run-1" || relayed.ContentType != "application/json" ||
		string(relayed.Body) != `{"a":1}` {
		t.Fatalf("relayed request = %+v", relayed)
	}
}

func TestOfficeRelayIsAbsentUnlessEnabled(t *testing.T) {
	resp, err := http.Get(newOfficeRelayTestServer(t, false).URL + "/office-relay/api/v1/office/runtime/tasks")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.8
func TestOfficeRelayIsTheOnlyRouteExemptedFromInstanceAuth(t *testing.T) {
	log := newTestLogger()
	cfg := &config.InstanceConfig{WorkDir: t.TempDir(), OfficeAPIRelay: true, AuthToken: "control-token"}
	backend := mcpserver.NewChannelBackendClient(log)
	t.Cleanup(backend.Close)
	router := NewServer(cfg, process.NewManager(cfg, log), nil, backend, log).router
	oversized := strings.Repeat("x", officerelay.MaxBodyBytes+1)
	for path, want := range map[string]int{
		"/office-relay/api/v1/office/x": http.StatusRequestEntityTooLarge,
		"/api/v1/status":                http.StatusUnauthorized,
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(oversized))
		req.Header.Set("Authorization", "Bearer run-token")
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s: status = %d, want %d", path, rec.Code, want)
		}
	}
}
