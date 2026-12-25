package lifecycle

import (
	"context"
	"encoding/json"
	"net"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	agentctl "github.com/kandev/kandev/internal/agent/runtime/agentctl"
	"github.com/kandev/kandev/internal/agent/runtime/lifecycle/skill"
	"github.com/kandev/kandev/internal/agentctl/server/api"
	"github.com/kandev/kandev/internal/agentctl/server/config"
	"github.com/kandev/kandev/internal/agentctl/server/process"
)

func newContainerWorkspaceForTest(t *testing.T) (string, *agentctl.Client) {
	t.Helper()
	workspace := t.TempDir()
	log := newTestLogger()
	cfg := &config.InstanceConfig{WorkDir: workspace}
	server := httptest.NewServer(api.NewServer(cfg, process.NewManager(cfg, log), nil, nil, log).Router())
	t.Cleanup(server.Close)
	host, portText, err := net.SplitHostPort(server.Listener.Addr().String())
	require.NoError(t, err)
	port, err := strconv.Atoi(portText)
	require.NoError(t, err)
	client := agentctl.NewClient(host, port, log)
	t.Cleanup(client.Close)
	return workspace, client
}

func skillManifestMetadata(t *testing.T, manifest skill.Manifest) map[string]interface{} {
	t.Helper()
	raw, err := json.Marshal(manifest)
	require.NoError(t, err)
	return map[string]interface{}{MetadataKeySkillManifestJSON: string(raw)}
}

func officeSkillManifest() skill.Manifest {
	return skill.Manifest{
		WorkspaceSlug: "acme", AgentID: "agent-1", ProjectSkillDir: ".claude/skills",
		Skills: []skill.Skill{{
			Slug: "protocol", Content: "# protocol",
			Files: []skill.SkillFile{{Path: "references/a.md", Content: "support"}},
		}},
		Instructions: []skill.InstructionFile{{Filename: "HEARTBEAT.md", Content: "checklist"}},
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.4
func TestRemoteDockerSkillsReplaceManagedSkillsAndKeepOthers(t *testing.T) {
	workspace, client := newContainerWorkspaceForTest(t)
	for _, name := range []string{"kandev-old", "team-skill"} {
		dir := filepath.Join(workspace, ".claude/skills", name)
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(name), 0o644))
	}
	writer := &recordingArchiveWriter{}

	err := newRemoteInputsForTest(t, writer).DeliverSkillManifest(
		context.Background(), "container-1", client, skillManifestMetadata(t, officeSkillManifest()))
	require.NoError(t, err)

	require.NoDirExists(t, filepath.Join(workspace, ".claude/skills/kandev-old"))
	require.FileExists(t, filepath.Join(workspace, ".claude/skills/team-skill/SKILL.md"))
	entries := writer.entries(t)
	require.Equal(t, "container-1", writer.calls[0].containerID)
	for name, body := range map[string]string{
		"workspace/.claude/skills/kandev-protocol/SKILL.md":           "# protocol",
		"workspace/.claude/skills/kandev-protocol/references/a.md":    "support",
		"root/.kandev/runtime/acme/instructions/agent-1/HEARTBEAT.md": "checklist",
	} {
		entry, ok := entryByName(entries, name)
		require.True(t, ok, "archive lacks %s", name)
		require.Equal(t, body, entry.body)
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.4
func TestRemoteDockerSkillsStartFromWorkspaceWithoutSkillDirectory(t *testing.T) {
	_, client := newContainerWorkspaceForTest(t)
	writer := &recordingArchiveWriter{}
	inputs := newRemoteInputsForTest(t, writer)
	require.NoError(t, inputs.DeliverSkillManifest(
		context.Background(), "container-1", client, skillManifestMetadata(t, officeSkillManifest())))
	require.Len(t, writer.entries(t), 3)

	require.NoError(t, inputs.DeliverSkillManifest(context.Background(), "container-1", nil, nil))
	require.Len(t, writer.calls, 1, "a launch without a manifest delivers nothing")
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.4
func TestRemoteDockerSkillsRejectUnsafePaths(t *testing.T) {
	_, client := newContainerWorkspaceForTest(t)
	for name, change := range map[string]func(*skill.Manifest){
		"skill directory": func(m *skill.Manifest) { m.ProjectSkillDir = "../etc" },
		"slug":            func(m *skill.Manifest) { m.Skills[0].Slug = "../x" },
		"support file":    func(m *skill.Manifest) { m.Skills[0].Files[0].Path = "../../x" },
		"workspace":       func(m *skill.Manifest) { m.WorkspaceSlug = ".." },
		"instruction":     func(m *skill.Manifest) { m.Instructions[0].Filename = "../x" },
	} {
		manifest := officeSkillManifest()
		change(&manifest)
		writer := &recordingArchiveWriter{}
		err := newRemoteInputsForTest(t, writer).DeliverSkillManifest(
			context.Background(), "container-1", client, skillManifestMetadata(t, manifest))
		require.Error(t, err, name)
		require.Empty(t, writer.calls, name)
	}
}

// @covers AC-OFFICE-REMOTE-DOCKER-002.4
func TestRemoteDockerCreateDeliversSkillsToNewAndReusedContainers(t *testing.T) {
	_, client := newContainerWorkspaceForTest(t)
	for _, reused := range []bool{false, true} {
		writer := &recordingArchiveWriter{}
		instance := &ExecutorInstance{InstanceID: "instance-1", ContainerID: "container-1", Client: client}
		exec := NewRemoteDockerExecutor(newTestLogger())
		exec.watchTransport = func(string, *remoteDockerSession) {}
		exec.connect = func(context.Context, *ExecutorCreateRequest) (*remoteDockerSession, error) {
			return &remoteDockerSession{inputs: newRemoteInputsForTest(t, writer)}, nil
		}
		exec.reconnect = func(context.Context, *remoteDockerSession, *ExecutorCreateRequest) (*ExecutorInstance, error) {
			if reused {
				return instance, nil
			}
			return nil, nil
		}
		exec.launch = func(context.Context, *remoteDockerSession, *ExecutorCreateRequest) (*ExecutorInstance, error) {
			return instance, nil
		}
		_, err := exec.CreateInstance(context.Background(), &ExecutorCreateRequest{
			InstanceID: "instance-1", Metadata: skillManifestMetadata(t, officeSkillManifest()),
		})
		require.NoError(t, err)
		require.Len(t, writer.calls, 1, "reused=%v", reused)
	}
}
