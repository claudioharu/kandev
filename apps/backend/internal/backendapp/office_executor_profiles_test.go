package backendapp

import (
	"context"
	"errors"
	"testing"

	officemodels "github.com/kandev/kandev/internal/office/models"
	officeservice "github.com/kandev/kandev/internal/office/service"
	"github.com/kandev/kandev/internal/office/shared"
	orchexecutor "github.com/kandev/kandev/internal/orchestrator/executor"
	"github.com/kandev/kandev/internal/task/models"
	"github.com/kandev/kandev/internal/task/repository/repoerrors"
)

type fakeExecutorStore struct {
	profiles  map[string]*models.ExecutorProfile
	executors map[string]*models.Executor
}

func (f fakeExecutorStore) GetExecutorProfile(_ context.Context, id string) (*models.ExecutorProfile, error) {
	if profile := f.profiles[id]; profile != nil {
		return profile, nil
	}
	return nil, repoerrors.ErrExecutorProfileNotFound
}

func (f fakeExecutorStore) GetExecutor(_ context.Context, id string) (*models.Executor, error) {
	if executor := f.executors[id]; executor != nil {
		return executor, nil
	}
	return nil, models.ErrExecutorNotFound
}

// @covers AC-OFFICE-REMOTE-DOCKER-001.7
func TestOfficeExecutorProfileValidatorAcceptsOnlySharedRemoteDocker(t *testing.T) {
	validator := officeExecutorProfileValidator{store: fakeExecutorStore{
		profiles: map[string]*models.ExecutorProfile{
			"ok":             {ID: "ok", ExecutorID: "remote"},
			"owned":          {ID: "owned", ExecutorID: "remote", OwnerUserID: "u-1"},
			"owned-executor": {ID: "owned-executor", ExecutorID: "private"},
			"local":          {ID: "local", ExecutorID: "local"},
			"orphan":         {ID: "orphan", ExecutorID: "gone"},
		},
		executors: map[string]*models.Executor{
			"remote":  {ID: "remote", Type: models.ExecutorTypeRemoteDocker},
			"private": {ID: "private", Type: models.ExecutorTypeRemoteDocker, OwnerUserID: "u-1"},
			"local":   {ID: "local", Type: models.ExecutorTypeLocalDocker},
		},
	}}
	if id, err := validator.ValidateRemoteDockerProfile(context.Background(), "ok"); err != nil || id != "remote" {
		t.Fatalf("shared profile: %q, %v", id, err)
	}
	for _, id := range []string{"missing", "owned", "owned-executor", "local", "orphan"} {
		if _, err := validator.ValidateRemoteDockerProfile(context.Background(), id); !errors.Is(err, shared.ErrExecutorPreferenceInvalid) {
			t.Errorf("%s: err = %v", id, err)
		}
	}
}

type fakeProfileLaunches struct{ err error }

func (f fakeProfileLaunches) ExecutorProfileLaunchRequest(
	_ context.Context, workspaceID, executorID, profileID string, env map[string]string,
) (*orchexecutor.LaunchAgentRequest, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &orchexecutor.LaunchAgentRequest{
		WorkspaceID: workspaceID, ExecutorType: "remote_docker", ExecutorConfig: map[string]string{"id": executorID},
		SetupScript: "prepare", Env: env, Metadata: map[string]interface{}{"executor_profile_id": profileID},
	}, nil
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.2
// @covers AC-OFFICE-REMOTE-DOCKER-002.6
func TestTasklessRunLaunchesWithExecutorProfile(t *testing.T) {
	launch := officeservice.LaunchContext{
		ExecutorID: "exec-1", ExecutorProfileID: "prof-1", Prompt: "go", Env: map[string]string{"KANDEV_RUN_ID": "run-1"},
	}
	agent := &officemodels.AgentInstance{ID: "agent-1", WorkspaceID: "ws-1"}
	launcher := &officeRunSessionLauncher{executorProfiles: fakeProfileLaunches{}}

	req, err := launcher.baseLaunchRequest(context.Background(), agent, launch, launch.Env)
	if err != nil {
		t.Fatal(err)
	}
	if req.ExecutorType != "remote_docker" || req.ExecutorConfig["id"] != "exec-1" || req.SetupScript != "prepare" ||
		req.Env["KANDEV_RUN_ID"] != "run-1" || req.Metadata["executor_profile_id"] != "prof-1" {
		t.Fatalf("launch request = %+v", req)
	}

	launcher.executorProfiles = fakeProfileLaunches{err: errors.New("profile was deleted")}
	if _, err := launcher.baseLaunchRequest(context.Background(), agent, launch, launch.Env); err == nil {
		t.Fatal("a failed profile resolution produced a launch request")
	}
	launch.ExecutorID, launch.ExecutorProfileID = "local_pc", ""
	req, err = launcher.baseLaunchRequest(context.Background(), agent, launch, launch.Env)
	if err != nil || req.ExecutorType != "local_pc" {
		t.Fatalf("local launch = %+v, %v", req, err)
	}
}
