package lifecycle

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	mcpmode "github.com/kandev/kandev/internal/common/mcpmode"
	"github.com/kandev/kandev/internal/common/officerelay"
	ws "github.com/kandev/kandev/pkg/websocket"
)

// @covers AC-OFFICE-REMOTE-DOCKER-002.5
func TestOfficeRelayIsEnabledOnlyForRemoteOfficeContainers(t *testing.T) {
	for _, tc := range []struct {
		executor, mode string
		want           bool
	}{
		{"remote_docker", mcpmode.Office, true},
		{"remote_docker", "", false},
		{"local_docker", mcpmode.Office, false},
	} {
		req := &ExecutorCreateRequest{McpMode: tc.mode, ExecutorType: tc.executor}
		container, err := buildDockerContainerConfig(req, tc.executor)
		require.NoError(t, err)
		fresh := buildContainerCreateInstanceRequest(container, "", false, false, false, false, nil)
		require.Equal(t, tc.want, fresh.OfficeAPIRelay, "fresh %+v", tc)
		require.Equal(t, tc.mode, fresh.McpMode, "fresh %+v", tc)
		require.Equal(t, tc.want, buildReconnectCreateInstanceRequest(req, "i-1").OfficeAPIRelay, "reconnect %+v", tc)
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.8
func TestOfficeRelayBindsRequestToExecutionAgent(t *testing.T) {
	inner := &recordingMCPHandler{}
	sm := newMCPStreamManager(t, inner, nil)
	msg, err := ws.NewRequest("r-1", officerelay.Action, officerelay.Request{Method: "GET", Path: "/api/v1/office/x"})
	require.NoError(t, err)
	handler := sm.mcpHandlerFor(&AgentExecution{ID: "e-1", AgentProfileID: "cli-profile", OfficeAgentProfileID: "agent-1"})

	resp, err := handler.Dispatch(context.Background(), msg)
	require.NoError(t, err)
	require.Equal(t, ws.MessageTypeError, resp.Type, "an unconfigured relay is unavailable")

	var gotAgent, gotPath string
	sm.setOfficeAPIRelay(func(_ context.Context, agentID string, req officerelay.Request) (officerelay.Response, error) {
		gotAgent, gotPath = agentID, req.Path
		return officerelay.Response{Status: 204}, nil
	})
	resp, err = handler.Dispatch(context.Background(), msg)
	require.NoError(t, err)
	var got officerelay.Response
	require.NoError(t, resp.ParsePayload(&got))
	require.Equal(t, 204, got.Status)
	require.Equal(t, "agent-1", gotAgent)
	require.Equal(t, "/api/v1/office/x", gotPath)
	require.Zero(t, inner.calls, "relay requests must not reach the shared dispatcher")
}
