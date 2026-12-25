package service_test

import (
	"context"
	"strings"
	"testing"

	"github.com/kandev/kandev/internal/office/models"
	"github.com/kandev/kandev/internal/office/service"
	"github.com/kandev/kandev/internal/office/shared"
)

type fakeProfileValidator map[string]string

func (f fakeProfileValidator) ValidateRemoteDockerProfile(_ context.Context, id string) (string, error) {
	if executorID, ok := f[id]; ok {
		return executorID, nil
	}
	return "", shared.ErrExecutorPreferenceInvalid
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.1
// @covers AC-OFFICE-REMOTE-DOCKER-002.2
// @covers AC-OFFICE-REMOTE-DOCKER-002.3
// @covers AC-OFFICE-REMOTE-DOCKER-002.6
// @covers AC-OFFICE-REMOTE-DOCKER-002.7
func TestSchedulerLaunchesSelectedExecutorProfile(t *testing.T) {
	const projectConfig = `{"type":"remote_docker","executor_profile_id":"project-profile"}`
	for _, tc := range []struct {
		name, preference, payload string
		executorID, profileID     string
		launches                  int
	}{
		{"agent before project", `{"type":"remote_docker","executor_profile_id":"agent-profile"}`, `{"task_id":"task-1"}`, "exec-agent", "agent-profile", 1},
		{"project profile", `{}`, `{"task_id":"task-1"}`, "exec-project", "project-profile", 1},
		{"without a task", `{"type":"remote_docker","executor_profile_id":"agent-profile"}`, `{}`, "exec-agent", "agent-profile", 1},
		{"local agent ignores project profile", `{"type":"local_pc"}`, `{"task_id":"task-1"}`, "local_pc", "", 1},
		{"deleted profile", `{"type":"remote_docker","executor_profile_id":"deleted"}`, `{"task_id":"task-1"}`, "", "", 0},
		{"no profile", `{"type":"remote_docker"}`, `{"task_id":"task-1"}`, "", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := newTestService(t, service.ServiceOptions{TaskStarter: &mockTaskStarter{}})
			svc.SetAgentTokenMinter(fakeAgentTokenMinter{token: "test-token"})
			svc.SetExecutorProfileValidator(fakeProfileValidator{"agent-profile": "exec-agent", "project-profile": "exec-project"})
			dispatcher := &captureDispatcher{}
			svc.SetRoutingDispatcher(dispatcher)
			ctx := context.Background()
			project := &models.Project{WorkspaceID: "ws-1", Name: "P", ExecutorConfig: projectConfig}
			if err := svc.CreateProject(ctx, project); err != nil {
				t.Fatal(err)
			}
			agent := makeAgent("worker-1", models.AgentRoleWorker)
			agent.WorkspaceID, agent.ExecutorPreference = "ws-1", tc.preference
			if err := svc.CreateAgentInstance(ctx, agent); err != nil {
				t.Fatal(err)
			}
			svc.ExecSQL(t, `INSERT INTO tasks (id, workspace_id, project_id, title, description, priority, created_at, updated_at)
				VALUES ('task-1', 'ws-1', ?, 'T', 'D', 'medium', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, project.ID)
			reason := service.RunReasonTaskAssigned
			if !strings.Contains(tc.payload, "task_id") {
				reason = service.RunReasonRoutineTrigger
			}
			if _, err := svc.QueueRun(ctx, agent.ID, reason, tc.payload, ""); err != nil {
				t.Fatal(err)
			}

			service.RunSchedulerTick(svc, ctx)

			if got := dispatcher.callCount(); got != tc.launches {
				t.Fatalf("launches = %d, want %d", got, tc.launches)
			}
			if got := dispatcher.lastCall(); got.ExecutorID != tc.executorID || got.ExecutorProfileID != tc.profileID {
				t.Fatalf("launch executor %q profile %q, want %q %q", got.ExecutorID, got.ExecutorProfileID, tc.executorID, tc.profileID)
			}
		})
	}
}
