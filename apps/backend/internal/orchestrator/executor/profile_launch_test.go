package executor

import (
	"context"
	"testing"

	"github.com/kandev/kandev/internal/task/models"
)

// @covers AC-OFFICE-REMOTE-DOCKER-002.2
// @covers AC-OFFICE-REMOTE-DOCKER-002.6
func TestProfileLaunchRequestAppliesCompleteProfile(t *testing.T) {
	repo := newMockRepository()
	repo.executors["exec-1"] = &models.Executor{
		ID: "exec-1", Type: models.ExecutorTypeRemoteDocker, Config: map[string]string{"ssh_host": "docker.example"},
	}
	repo.executorProfiles["prof-1"] = &models.ExecutorProfile{
		ID: "prof-1", ExecutorID: "exec-1", PrepareScript: "prepare", McpPolicy: `{"allow":[]}`,
		Config:  map[string]string{"image_tag": "agent:1"},
		EnvVars: []models.ProfileEnvVar{{Key: "FOO", Value: "bar"}},
	}
	exec := newTestExecutor(t, &mockAgentManager{}, repo)

	req, err := exec.ProfileLaunchRequest(context.Background(), "ws-1", "exec-1", "prof-1", map[string]string{"KANDEV_RUN_ID": "run-1"})
	if err != nil {
		t.Fatal(err)
	}
	if req.ExecutorType != "remote_docker" || req.ExecutorConfig["ssh_host"] != "docker.example" || req.SetupScript != "prepare" ||
		!req.ExecutorProfileResolved || req.Metadata["image_tag_override"] != "agent:1" || req.Metadata["executor_mcp_policy"] != `{"allow":[]}` ||
		req.Metadata["executor_profile_id"] != "prof-1" || req.AgentAuthMode == "" || req.Env["KANDEV_RUN_ID"] != "run-1" {
		t.Fatalf("incomplete launch request: %+v", req)
	}
	found := false
	for _, definition := range req.EnvironmentDefinitions {
		found = found || (definition.Key == "FOO" && definition.Literal == "bar")
	}
	if !found {
		t.Fatal("profile environment is missing")
	}

	if _, err := exec.ProfileLaunchRequest(context.Background(), "ws-1", "exec-1", "deleted", nil); err == nil {
		t.Fatal("a deleted profile was launched")
	}
}
