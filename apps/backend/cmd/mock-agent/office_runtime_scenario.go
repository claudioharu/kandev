package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const officeRuntimeCommandTimeout = 30 * time.Second

// scenarioOfficeRuntime acts as an Office agent does: it reads a delivered
// skill and updates Kandev with the command line named by its own environment.
func scenarioOfficeRuntime(e *emitter) {
	report, err := reportOfficeRuntime(e.ctx, ".")
	if err != nil {
		e.text("OFFICE_RUNTIME_FAILED " + err.Error())
		return
	}
	e.text(report)
}

// reportOfficeRuntime comments on the run's task, or records agent memory when
// the run has no task. The report names the host that ran the command.
func reportOfficeRuntime(ctx context.Context, workspace string) (string, error) {
	skills, err := filepath.Glob(filepath.Join(workspace, ".agents", "skills", "kandev-*", "SKILL.md"))
	if err != nil {
		return "", err
	}
	if len(skills) == 0 {
		return "", errors.New("no Kandev skill in the workspace")
	}
	if _, err := os.ReadFile(skills[0]); err != nil {
		return "", fmt.Errorf("read skill: %w", err)
	}
	host, err := os.Hostname()
	if err != nil {
		return "", err
	}
	report := fmt.Sprintf("OFFICE_RUNTIME_OK skill=%s host=%s", filepath.Base(filepath.Dir(skills[0])), host)
	command := "kandev memory set --layer knowledge --key office-runtime --content"
	if os.Getenv("KANDEV_TASK_ID") != "" {
		command = "kandev comment add --body"
	}
	args := append(strings.Fields(command), report)
	ctx, cancel := context.WithTimeout(ctx, officeRuntimeCommandTimeout)
	defer cancel()
	output, err := exec.CommandContext(ctx, os.Getenv("KANDEV_CLI"), args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("run the Kandev command line: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return report, nil
}
