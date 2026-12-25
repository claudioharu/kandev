package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfficeRuntimeReportUsesTheRunEnvironment(t *testing.T) {
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	report := "OFFICE_RUNTIME_OK skill=kandev-protocol host=" + host
	for _, tt := range []struct {
		name, taskID, want string
	}{
		{name: "task run", taskID: "task-1", want: "kandev comment add --body " + report},
		{name: "taskless run", want: "kandev memory set --layer knowledge --key office-runtime --content " + report},
	} {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeOfficeSkill(t, root, "kandev-protocol")
			calls := filepath.Join(root, "calls")
			t.Setenv("KANDEV_CLI", writeOfficeCLI(t, root, "echo \"$@\" > "+calls))
			t.Setenv("KANDEV_TASK_ID", tt.taskID)

			got, err := reportOfficeRuntime(t.Context(), root)
			if err != nil || got != report {
				t.Fatalf("reportOfficeRuntime() = (%q, %v), want %q", got, err, report)
			}
			sent, err := os.ReadFile(calls)
			if err != nil || strings.TrimSpace(string(sent)) != tt.want {
				t.Fatalf("CLI arguments = (%q, %v), want %q", sent, err, tt.want)
			}
		})
	}
}

func TestOfficeRuntimeReportNamesTheMissingInput(t *testing.T) {
	root := t.TempDir()
	t.Setenv("KANDEV_CLI", writeOfficeCLI(t, root, "echo relay refused >&2; exit 1"))
	if _, err := reportOfficeRuntime(t.Context(), root); err == nil || !strings.Contains(err.Error(), "skill") {
		t.Fatalf("missing skill error = %v", err)
	}
	writeOfficeSkill(t, root, "kandev-protocol")
	if _, err := reportOfficeRuntime(t.Context(), root); err == nil || !strings.Contains(err.Error(), "relay refused") {
		t.Fatalf("CLI failure error = %v", err)
	}
}

func writeOfficeSkill(t *testing.T, root, name string) {
	t.Helper()
	dir := filepath.Join(root, ".agents", "skills", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("# "+name), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeOfficeCLI(t *testing.T, root, body string) string {
	t.Helper()
	path := filepath.Join(root, "agentctl")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}
