package backendapp

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/kandev/kandev/internal/common/officerelay"
	officeagents "github.com/kandev/kandev/internal/office/agents"
)

const officeAPIRelayTimeout = 30 * time.Second

type officeTokenValidator interface {
	ValidateAgentJWT(token string) (*officeagents.AgentClaims, error)
}

// officeAPIRelay forwards Office command line requests from remote containers
// to this backend's own API. The API can be unauthenticated on a single-user
// installation, so the relay itself must bind each request to its agent.
type officeAPIRelay struct {
	baseURL string
	tokens  officeTokenValidator
	client  *http.Client
}

func newOfficeAPIRelay(baseURL string, tokens officeTokenValidator) *officeAPIRelay {
	return &officeAPIRelay{baseURL: baseURL, tokens: tokens, client: &http.Client{
		Timeout: officeAPIRelayTimeout,
		// A redirect could leave the allowed paths.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// RelayOfficeAPI performs one API call for the agent that owns the execution.
func (r *officeAPIRelay) RelayOfficeAPI(
	ctx context.Context, agentProfileID string, relayed officerelay.Request,
) (officerelay.Response, error) {
	if !r.authorized(agentProfileID, relayed) {
		return officerelay.Response{
			Status: http.StatusForbidden, ContentType: "application/json",
			Body: []byte(`{"error":"office API relay request is not permitted"}`),
		}, nil
	}
	req, err := http.NewRequestWithContext(ctx, relayed.Method, r.baseURL+relayed.Path, bytes.NewReader(relayed.Body))
	if err != nil {
		return officerelay.Response{}, fmt.Errorf("create office API relay request: %w", err)
	}
	req.URL.RawQuery = relayed.Query
	req.Header.Set("Authorization", relayed.Authorization)
	if relayed.ContentType != "" {
		req.Header.Set("Content-Type", relayed.ContentType)
	}
	if relayed.RunID != "" {
		req.Header.Set("X-Kandev-Run-Id", relayed.RunID)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return officerelay.Response{}, fmt.Errorf("call office API: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, officerelay.MaxBodyBytes+1))
	if err != nil {
		return officerelay.Response{}, fmt.Errorf("read office API response: %w", err)
	}
	if len(body) > officerelay.MaxBodyBytes {
		return officerelay.Response{}, fmt.Errorf("office API response exceeds %d bytes", officerelay.MaxBodyBytes)
	}
	return officerelay.Response{
		Status: resp.StatusCode, ContentType: resp.Header.Get("Content-Type"), Body: body,
	}, nil
}

func (r *officeAPIRelay) authorized(agentProfileID string, relayed officerelay.Request) bool {
	if agentProfileID == "" || !officerelay.AllowedPath(relayed.Path) || len(relayed.Body) > officerelay.MaxBodyBytes {
		return false
	}
	token, ok := strings.CutPrefix(relayed.Authorization, "Bearer ")
	if !ok {
		return false
	}
	claims, err := r.tokens.ValidateAgentJWT(token)
	return err == nil && claims.AgentProfileID == agentProfileID
}
