package agents

import (
	"context"
	"errors"
	"testing"

	"github.com/kandev/kandev/internal/office/models"
	"github.com/kandev/kandev/internal/office/shared"
)

type fakeProfileValidator map[string]string

func (f fakeProfileValidator) ValidateRemoteDockerProfile(_ context.Context, id string) (string, error) {
	if executorID, ok := f[id]; ok {
		return executorID, nil
	}
	return "", shared.ErrExecutorPreferenceInvalid
}

const (
	sharedProfilePreference  = `{"type":"remote_docker","executor_profile_id":"shared"}`
	missingProfilePreference = `{"type":"remote_docker","executor_profile_id":"missing"}`
)

func preferenceAgent(name, preference string) *models.AgentInstance {
	return &models.AgentInstance{
		WorkspaceID: "ws-1", Name: name, Role: models.AgentRoleWorker,
		Status: models.AgentStatusIdle, ExecutorPreference: preference,
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-001.7
func TestAgentWritesValidateExecutorProfile(t *testing.T) {
	svc, _ := newTestAgentService(t)
	profiles := fakeProfileValidator{"shared": "exec-1"}
	svc.SetExecutorProfileValidator(profiles)
	ctx := context.Background()

	if err := svc.CreateAgentInstance(ctx, preferenceAgent("bad", missingProfilePreference)); !errors.Is(err, shared.ErrExecutorPreferenceInvalid) {
		t.Fatalf("create with a missing profile: %v", err)
	}
	agent := preferenceAgent("good", sharedProfilePreference)
	if err := svc.CreateAgentInstance(ctx, agent); err != nil {
		t.Fatal(err)
	}
	changed := *agent
	changed.Name, changed.ExecutorPreference = "renamed", missingProfilePreference
	if err := svc.UpdateAgentInstancePatch(ctx, &changed, nil); !errors.Is(err, shared.ErrExecutorPreferenceInvalid) {
		t.Fatalf("update to a missing profile: %v", err)
	}
	stored, err := svc.GetAgentFromConfig(ctx, agent.ID)
	if err != nil || stored.Name != "good" || stored.ExecutorPreference != sharedProfilePreference {
		t.Fatalf("rejected update changed the agent: %+v, %v", stored, err)
	}

	// An unrelated edit still works after the saved profile is deleted.
	delete(profiles, "shared")
	stored.Name = "renamed"
	if err := svc.UpdateAgentInstancePatch(ctx, stored, nil); err != nil {
		t.Fatalf("unrelated update: %v", err)
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-001.8
func TestAgentCallerCannotSelectExecutorProfileButCanPassItOn(t *testing.T) {
	svc, _ := newTestAgentService(t)
	svc.SetExecutorProfileValidator(fakeProfileValidator{"shared": "exec-1"})
	ctx := context.Background()
	caller := preferenceAgent("caller", sharedProfilePreference)
	if err := svc.CreateAgentInstance(ctx, caller); err != nil {
		t.Fatal(err)
	}
	if err := svc.CreateAgentInstanceWithCaller(ctx, preferenceAgent("picked", sharedProfilePreference), caller, ""); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("agent-selected profile: %v", err)
	}
	inherited := preferenceAgent("inherited", "")
	if err := svc.CreateAgentInstanceWithCaller(ctx, inherited, caller, ""); err != nil {
		t.Fatal(err)
	}
	if inherited.ExecutorPreference != sharedProfilePreference {
		t.Fatalf("inherited preference = %q", inherited.ExecutorPreference)
	}
}
