package backendapp

import (
	"context"
	"errors"
	"fmt"

	runtimeapi "github.com/kandev/kandev/internal/agent/runtime"
	"github.com/kandev/kandev/internal/office/models"
	officeservice "github.com/kandev/kandev/internal/office/service"
	officeshared "github.com/kandev/kandev/internal/office/shared"
	orchexecutor "github.com/kandev/kandev/internal/orchestrator/executor"
	taskmodels "github.com/kandev/kandev/internal/task/models"
	"github.com/kandev/kandev/internal/task/repository/repoerrors"
)

type officeExecutorStore interface {
	GetExecutorProfile(ctx context.Context, id string) (*taskmodels.ExecutorProfile, error)
	GetExecutor(ctx context.Context, id string) (*taskmodels.Executor, error)
}

// officeExecutorProfileValidator accepts remote Docker profiles that every user
// of the installation shares. Office agents run without a personal identity, so
// a profile that one user owns is not theirs to use.
type officeExecutorProfileValidator struct {
	store officeExecutorStore
}

var _ officeshared.ExecutorProfileValidator = officeExecutorProfileValidator{}

func (v officeExecutorProfileValidator) ValidateRemoteDockerProfile(ctx context.Context, profileID string) (string, error) {
	profile, err := v.store.GetExecutorProfile(ctx, profileID)
	if errors.Is(err, repoerrors.ErrExecutorProfileNotFound) || (err == nil && profile == nil) {
		return "", fmt.Errorf("%w: executor profile %q was not found", officeshared.ErrExecutorPreferenceInvalid, profileID)
	}
	if err != nil {
		return "", fmt.Errorf("load executor profile: %w", err)
	}
	executor, err := v.store.GetExecutor(ctx, profile.ExecutorID)
	if errors.Is(err, taskmodels.ErrExecutorNotFound) || (err == nil && executor == nil) {
		return "", fmt.Errorf("%w: the executor of profile %q was not found", officeshared.ErrExecutorPreferenceInvalid, profileID)
	}
	if err != nil {
		return "", fmt.Errorf("load executor: %w", err)
	}
	if executor.Type != taskmodels.ExecutorTypeRemoteDocker {
		return "", fmt.Errorf("%w: executor profile %q is not a remote Docker profile", officeshared.ErrExecutorPreferenceInvalid, profileID)
	}
	if profile.OwnerUserID != "" || executor.OwnerUserID != "" {
		return "", fmt.Errorf("%w: executor profile %q is not shared", officeshared.ErrExecutorPreferenceInvalid, profileID)
	}
	return executor.ID, nil
}

// executorProfileLauncher applies an executor profile to a launch without a task.
type executorProfileLauncher interface {
	ExecutorProfileLaunchRequest(
		ctx context.Context, workspaceID, executorID, profileID string, env map[string]string,
	) (*orchexecutor.LaunchAgentRequest, error)
}

// baseLaunchRequest returns the executor part of a taskless launch.
func (l *officeRunSessionLauncher) baseLaunchRequest(
	ctx context.Context, agent *models.AgentInstance, launch officeservice.LaunchContext, env map[string]string,
) (*runtimeapi.LaunchRequest, error) {
	if launch.ExecutorProfileID == "" {
		return &runtimeapi.LaunchRequest{WorkspaceID: agent.WorkspaceID, ExecutorType: launch.ExecutorID, Env: env}, nil
	}
	if l.executorProfiles == nil {
		return nil, errors.New("executor profile launch is not configured")
	}
	resolved, err := l.executorProfiles.ExecutorProfileLaunchRequest(
		ctx, agent.WorkspaceID, launch.ExecutorID, launch.ExecutorProfileID, env)
	if err != nil {
		return nil, fmt.Errorf("apply executor profile: %w", err)
	}
	return buildLifecycleLaunchRequest(resolved, "", agent.ID), nil
}
