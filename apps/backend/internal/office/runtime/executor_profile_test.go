package runtime

import (
	"context"
	"errors"
	"testing"

	"github.com/kandev/kandev/internal/office/models"
	"github.com/kandev/kandev/internal/office/shared"
)

// @covers AC-OFFICE-REMOTE-DOCKER-001.8
func TestRuntimeActionsRejectAgentSelectedExecutorProfile(t *testing.T) {
	const selected = `{"type":"remote_docker","executor_profile_id":"shared"}`
	creator := &recordingAgentCreator{}
	actions := NewActions(ActionDependencies{Agents: creator})
	runCtx := RunContext{AgentID: "ceo-1", WorkspaceID: "ws-1", Capabilities: Capabilities{
		CanCreateAgents: true, CanUpdateTaskStatus: true, CanCreateProjects: true,
	}}
	_, err := actions.CreateAgent(context.Background(), runCtx, &models.AgentInstance{ID: "ceo-1"}, CreateAgentInput{
		Name: "Builder", Role: string(models.AgentRoleWorker), ExecutorPreference: selected,
	})
	if !errors.Is(err, shared.ErrForbidden) || len(creator.calls) != 0 {
		t.Fatalf("create agent: err %v, calls %d", err, len(creator.calls))
	}
	if err := rejectAgentSelectedProfile(selected, `{"type":"local_pc"}`); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("changed preference: %v", err)
	}
	if err := rejectAgentSelectedProfile(selected, selected); err != nil {
		t.Fatalf("unchanged preference: %v", err)
	}
}
