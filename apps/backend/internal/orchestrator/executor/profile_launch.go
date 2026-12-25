package executor

import (
	"context"
	"fmt"

	"github.com/kandev/kandev/internal/task/models"
)

// applyExecutorConfigToLaunch copies a resolved executor and profile to a launch.
func applyExecutorConfigToLaunch(req *LaunchAgentRequest, config executorConfig) {
	req.ExecutorType = config.ExecutorType
	req.ExecutorProfileConfig = config.ProfileConfig
	req.ExecutorProfileResolved = config.ProfileResolved
	req.ExecutorProfileEnvVars = append([]models.ProfileEnvVar(nil), config.ProfileEnvVars...)
	req.AgentAuthMode = config.AgentAuthMode
	req.AgentAuthModeExplicit = config.AgentAuthModeExplicit
	if config.ExecutorID != "" {
		req.ExecutorConfig = config.ExecutorCfg
		req.SetupScript = config.SetupScript
	}
}

// ProfileLaunchRequest builds the executor part of a launch that has no task.
// It applies the profile exactly as a task launch does. env holds the values
// that the caller supplies for the agent process.
func (e *Executor) ProfileLaunchRequest(
	ctx context.Context, workspaceID, executorID, profileID string, env map[string]string,
) (*LaunchAgentRequest, error) {
	config := e.resolveExecutorConfig(ctx, executorID, workspaceID, map[string]interface{}{
		"executor_profile_id": profileID,
	})
	if err := e.admitConcreteExecutorRuntime(config); err != nil {
		return nil, err
	}
	if !config.ProfileResolved {
		return nil, fmt.Errorf("executor profile %q was not found", profileID)
	}
	req := &LaunchAgentRequest{
		WorkspaceID: workspaceID,
		OwnerUserID: e.managedRuntimeOwnerUserID(ctx, workspaceID),
		Env:         cloneStringMap(env),
		Metadata:    config.Metadata,
	}
	applyExecutorConfigToLaunch(req, config)
	if executorNeedsResolvedCredentials(config.ExecutorType) {
		if err := e.applyContainerCredentials(ctx, req, config.Metadata); err != nil {
			return nil, err
		}
	}
	if err := e.resolveLaunchEnvironment(ctx, req, config.ProfileEnvVars, nil); err != nil {
		return nil, err
	}
	return req, nil
}
