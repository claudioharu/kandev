package lifecycle

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kandev/kandev/internal/task/models"
)

// @covers AC-OFFICE-REMOTE-DOCKER-002.1
// @covers AC-OFFICE-REMOTE-DOCKER-002.2
func TestDockerPrepareScriptWithoutRepositoryCreatesWorkspace(t *testing.T) {
	stored := DefaultPrepareScript(string(models.ExecutorTypeRemoteDocker))
	for name, metadata := range map[string]map[string]interface{}{
		"default script": {},
		"stored profile": {MetadataKeySetupScript: stored},
	} {
		t.Run(name, func(t *testing.T) {
			script, err := resolveDockerPrepareScript(
				&ExecutorCreateRequest{Metadata: metadata}, string(models.ExecutorTypeRemoteDocker))
			if err != nil {
				t.Fatalf("resolve prepare script: %v", err)
			}
			home := t.TempDir()
			workspace := filepath.Join(home, "container-workspace")
			cmd := exec.Command("sh", "-c", strings.ReplaceAll(script, dockerWorkspacePath, workspace))
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("prepare script failed: %v\n%s", err, output)
			}
			if info, err := os.Stat(workspace); err != nil || !info.IsDir() {
				t.Fatalf("workspace was not created: %v", err)
			}
		})
	}
}

func TestDockerPrepareScriptKeepsCloneForUnreachableLocalRepository(t *testing.T) {
	script, err := resolveDockerPrepareScript(&ExecutorCreateRequest{Metadata: map[string]interface{}{
		MetadataKeyRepositoryPath: t.TempDir(),
	}}, string(models.ExecutorTypeRemoteDocker))
	if err != nil {
		t.Fatalf("resolve prepare script: %v", err)
	}
	if !strings.Contains(script, "git clone") {
		t.Fatal("a repository without a reachable origin was silently skipped")
	}
}
