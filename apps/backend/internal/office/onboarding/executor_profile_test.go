package onboarding

import (
	"context"
	"errors"
	"testing"

	"github.com/kandev/kandev/internal/office/shared"
)

type fakeProfileValidator map[string]string

func (f fakeProfileValidator) ValidateRemoteDockerProfile(_ context.Context, id string) (string, error) {
	if executorID, ok := f[id]; ok {
		return executorID, nil
	}
	return "", shared.ErrExecutorPreferenceInvalid
}

// @covers AC-OFFICE-REMOTE-DOCKER-001.7
func TestCompleteOnboardingValidatesExecutorProfileBeforeCreatingAnything(t *testing.T) {
	svc, _, repo, _ := newTestOnboardingServiceWithRepo(t)
	svc.SetExecutorProfileValidator(fakeProfileValidator{"shared": "exec-1"})
	ctx := context.Background()
	req := CompleteRequest{
		WorkspaceName: "default", TaskPrefix: "TST", AgentName: "CEO",
		ExecutorPreference: "remote_docker", ExecutorProfileID: "missing",
	}
	if _, err := svc.CompleteOnboarding(ctx, req); !errors.Is(err, shared.ErrExecutorPreferenceInvalid) {
		t.Fatalf("missing profile: %v", err)
	}
	if state, err := svc.GetOnboardingState(ctx); err != nil || state.Completed {
		t.Fatalf("rejected onboarding completed: %+v, %v", state, err)
	}
	req.ExecutorProfileID = "shared"
	result, err := svc.CompleteOnboarding(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	agent, err := repo.GetAgentInstance(ctx, result.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"type":"remote_docker","executor_profile_id":"shared"}`; agent.ExecutorPreference != want {
		t.Fatalf("preference = %s, want %s", agent.ExecutorPreference, want)
	}
}
