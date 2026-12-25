package orchestrator

import (
	"context"

	"github.com/kandev/kandev/internal/orchestrator/executor"
)

// ExecutorProfileLaunchRequest builds the executor part of a launch that has no
// task, with the selected executor profile applied.
func (s *Service) ExecutorProfileLaunchRequest(
	ctx context.Context, workspaceID, executorID, profileID string, env map[string]string,
) (*executor.LaunchAgentRequest, error) {
	return s.executor.ProfileLaunchRequest(ctx, workspaceID, executorID, profileID, env)
}
