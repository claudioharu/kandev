// Package officerelay defines the contract that carries Office command line
// requests from a remote container to the backend over the agent stream.
package officerelay

import (
	"fmt"
	"net/url"
	"path"
	"strings"
)

// Action identifies a relay request on the agent stream.
const Action = "office.api_relay"

// RoutePrefix is the agentctl instance route that accepts relay requests.
const RoutePrefix = "/office-relay"

// APIURLEnv names the API address in the agent environment.
const APIURLEnv = "KANDEV_API_URL"

// MaxBodyBytes bounds request and response bodies.
const MaxBodyBytes = 10 << 20

// Request is one Office API call. Its content is controlled by the container.
type Request struct {
	Method string `json:"method"`
	// Path is the escaped API path without the route prefix.
	Path          string `json:"path"`
	Query         string `json:"query,omitempty"`
	ContentType   string `json:"content_type,omitempty"`
	Authorization string `json:"authorization"`
	RunID         string `json:"run_id,omitempty"`
	Body          []byte `json:"body,omitempty"`
}

// Response is the API result returned to the command line.
type Response struct {
	Status      int    `json:"status"`
	ContentType string `json:"content_type,omitempty"`
	Body        []byte `json:"body,omitempty"`
}

// AllowedPath reports whether the relay can forward an escaped API path. It
// accepts only the operations that the Office command line uses, and rejects
// any path that could resolve to a different route after decoding.
func AllowedPath(escapedPath string) bool {
	if strings.ContainsAny(escapedPath, "?#") {
		return false
	}
	decoded, err := url.PathUnescape(escapedPath)
	if err != nil || strings.Contains(decoded, `\`) || path.Clean(decoded) != decoded ||
		strings.Count(decoded, "/") != strings.Count(escapedPath, "/") {
		return false
	}
	if strings.HasPrefix(decoded, "/api/v1/office/") {
		return true
	}
	taskPath, ok := strings.CutPrefix(decoded, "/api/v1/tasks/")
	if !ok {
		return false
	}
	segments := strings.Split(taskPath, "/")
	return len(segments) >= 2 && segments[1] == "documents"
}

// AgentAPIURL is the API address that an agent beside the relay must use.
func AgentAPIURL(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d%s/api/v1", port, RoutePrefix)
}
