package backendapp

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kandev/kandev/internal/common/officerelay"
	officeagents "github.com/kandev/kandev/internal/office/agents"
)

type fakeOfficeTokens map[string]string

func (f fakeOfficeTokens) ValidateAgentJWT(token string) (*officeagents.AgentClaims, error) {
	agentID, ok := f[token]
	if !ok {
		return nil, errors.New("invalid token")
	}
	return &officeagents.AgentClaims{AgentProfileID: agentID}, nil
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.5
func TestOfficeAPIRelayForwardsMatchingAgent(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		if req.Method != http.MethodPost || req.URL.RequestURI() != "/api/v1/office/runtime/tasks?limit=2" ||
			req.Header.Get("Authorization") != "Bearer mine" || req.Header.Get("X-Kandev-Run-Id") != "run-1" ||
			req.Header.Get("Content-Type") != "application/json" || string(body) != `{"title":"x"}` {
			t.Errorf("unexpected request: %s %s %v %q", req.Method, req.URL, req.Header, body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":"t-1"}`)
	}))
	defer api.Close()

	got, err := newOfficeAPIRelay(api.URL, fakeOfficeTokens{"mine": "agent-1"}).RelayOfficeAPI(
		context.Background(), "agent-1", officerelay.Request{
			Method: http.MethodPost, Path: "/api/v1/office/runtime/tasks", Query: "limit=2",
			ContentType: "application/json", Authorization: "Bearer mine", RunID: "run-1", Body: []byte(`{"title":"x"}`),
		})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != http.StatusCreated || got.ContentType != "application/json" || string(got.Body) != `{"id":"t-1"}` {
		t.Fatalf("response = %+v body %q", got, got.Body)
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.8
func TestOfficeAPIRelayRejectsUntrustedRequests(t *testing.T) {
	calls := 0
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Location", "/api/v1/executors")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer api.Close()
	relay := newOfficeAPIRelay(api.URL, fakeOfficeTokens{"mine": "agent-1", "other": "agent-2"})
	const allowed = "/api/v1/office/runtime/tasks"
	for name, tc := range map[string]struct {
		agentID, auth, path string
	}{
		"missing token":   {"agent-1", "", allowed},
		"invalid token":   {"agent-1", "Bearer forged", allowed},
		"foreign agent":   {"agent-1", "Bearer other", allowed},
		"unknown agent":   {"", "Bearer mine", allowed},
		"disallowed path": {"agent-1", "Bearer mine", "/api/v1/executors"},
	} {
		got, err := relay.RelayOfficeAPI(context.Background(), tc.agentID,
			officerelay.Request{Method: http.MethodGet, Path: tc.path, Authorization: tc.auth})
		if err != nil || got.Status != http.StatusForbidden {
			t.Errorf("%s: response %+v, err %v", name, got, err)
		}
	}
	if calls != 0 {
		t.Fatalf("rejected requests reached the API %d times", calls)
	}
	// Positive control: the same setup reaches the API, and its redirect is not followed.
	got, err := relay.RelayOfficeAPI(context.Background(), "agent-1",
		officerelay.Request{Method: http.MethodGet, Path: allowed, Authorization: "Bearer mine"})
	if err != nil || got.Status != http.StatusTemporaryRedirect || calls != 1 {
		t.Fatalf("control: response %+v, err %v, calls %d", got, err, calls)
	}
}
