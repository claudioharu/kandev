package lifecycle

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"time"

	"go.uber.org/zap"

	agentctl "github.com/kandev/kandev/internal/agent/runtime/agentctl"
	"github.com/kandev/kandev/internal/agent/runtime/lifecycle/skill"
	"github.com/kandev/kandev/internal/agentctl/types/streams"
)

const (
	managedSkillDirPrefix               = "kandev-"
	skillFileName                       = "SKILL.md"
	remoteDockerFailedLaunchCleanupTime = 30 * time.Second
)

// containerWorkspaceFiles lists and removes files in the container workspace.
// Both operations are confined to the workspace by agentctl.
type containerWorkspaceFiles interface {
	RequestFileTree(ctx context.Context, path string, depth int) (*agentctl.FileTreeResponse, error)
	DeleteFile(ctx context.Context, path, repo string) (*streams.FileDeleteResponse, error)
}

// deliverSkills gives a ready container the current skills and instructions.
// agentctl answers only after the prepare script ends, so the workspace clone
// is complete, and the agent process has not started yet.
func (r *RemoteDockerExecutor) deliverSkills(
	ctx context.Context, session *remoteDockerSession, req *ExecutorCreateRequest, instance *ExecutorInstance,
) error {
	if getMetadataString(req.Metadata, MetadataKeySkillManifestJSON) == "" {
		return nil
	}
	if err := session.inputs.DeliverSkillManifest(ctx, instance.ContainerID, instance.Client, req.Metadata); err != nil {
		return fmt.Errorf("remote docker: deliver agent skills: %w", err)
	}
	return nil
}

// discardFailedLaunch removes a container that this launch created and that no
// caller will receive.
func (r *RemoteDockerExecutor) discardFailedLaunch(
	ctx context.Context, session *remoteDockerSession, instance *ExecutorInstance,
) {
	if session.dockerClient == nil {
		return
	}
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), remoteDockerFailedLaunchCleanupTime)
	defer cancel()
	if err := session.dockerClient.RemoveContainer(cleanupCtx, instance.ContainerID, true); err != nil {
		r.logger.Warn("remote docker: failed to remove the container of a failed launch",
			zap.String("container_id", instance.ContainerID), zap.Error(err))
	}
}

// DeliverSkillManifest replaces the Kandev-managed skills in a container and
// writes the agent's instruction files. The archive is complete before any
// removal, so an unsafe manifest changes nothing.
func (r *remoteContainerInputs) DeliverSkillManifest(
	ctx context.Context, containerID string, workspace containerWorkspaceFiles, metadata map[string]interface{},
) error {
	raw := getMetadataString(metadata, MetadataKeySkillManifestJSON)
	if raw == "" {
		return nil
	}
	var manifest skill.Manifest
	if err := json.Unmarshal([]byte(raw), &manifest); err != nil {
		return fmt.Errorf("decode skill manifest: %w", err)
	}
	projectDir := manifest.ProjectSkillDir
	if projectDir == "" {
		projectDir = skill.DefaultProjectSkillDir
	}
	projectDir, ok := kubernetesSafeRelativePath(projectDir)
	if !ok {
		return fmt.Errorf("skill manifest project directory is unsafe")
	}
	up := newTarFileUploader()
	if err := addManifestSkills(ctx, up, path.Join(dockerWorkspacePath, projectDir), manifest.Skills); err != nil {
		return err
	}
	if err := addManifestInstructions(ctx, up, &manifest); err != nil {
		return err
	}
	if err := removeManagedSkills(ctx, workspace, projectDir); err != nil {
		return err
	}
	return r.deliver(ctx, containerID, up)
}

func addManifestSkills(ctx context.Context, up FileUploader, projectRoot string, skills []skill.Skill) error {
	claimed := make(map[string]bool, len(skills))
	for _, item := range skills {
		dirName := skill.DirName(item.Slug)
		if !validSlugRe.MatchString(item.Slug) || !kubernetesSafeComponent(dirName) {
			return fmt.Errorf("skill manifest slug %q is unsafe", item.Slug)
		}
		if claimed[dirName] {
			continue
		}
		claimed[dirName] = true
		root := path.Join(projectRoot, dirName)
		if err := up.WriteFile(ctx, path.Join(root, skillFileName), []byte(item.Content), 0o644); err != nil {
			return err
		}
		for _, support := range item.Files {
			relative, safe := kubernetesSafeRelativePath(support.Path)
			if !safe || relative == skillFileName {
				return fmt.Errorf("skill manifest support path %q is unsafe", support.Path)
			}
			if err := up.WriteFile(ctx, path.Join(root, relative), []byte(support.Content), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

func addManifestInstructions(ctx context.Context, up FileUploader, manifest *skill.Manifest) error {
	if len(manifest.Instructions) == 0 {
		return nil
	}
	if !kubernetesSafeComponent(manifest.WorkspaceSlug) || !kubernetesSafeComponent(manifest.AgentID) {
		return fmt.Errorf("skill manifest instruction identity is unsafe")
	}
	root := skill.ContainerInstructionsDir(manifest.WorkspaceSlug, manifest.AgentID)
	for _, instruction := range manifest.Instructions {
		if !kubernetesSafeComponent(instruction.Filename) {
			return fmt.Errorf("skill manifest instruction filename %q is unsafe", instruction.Filename)
		}
		if err := up.WriteFile(ctx, path.Join(root, instruction.Filename), []byte(instruction.Content), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// removeManagedSkills deletes the Kandev-managed skill directories. It walks
// one level at a time because a missing skill directory is normal, but a failed
// listing must not be mistaken for one.
func removeManagedSkills(ctx context.Context, workspace containerWorkspaceFiles, projectDir string) error {
	current := ""
	for _, segment := range strings.Split(projectDir, "/") {
		names, err := listContainerDirectory(ctx, workspace, current)
		if err != nil {
			return err
		}
		if !names[segment] {
			return nil
		}
		current = path.Join(current, segment)
	}
	names, err := listContainerDirectory(ctx, workspace, current)
	if err != nil {
		return err
	}
	for name := range names {
		if !strings.HasPrefix(name, managedSkillDirPrefix) {
			continue
		}
		if _, err := workspace.DeleteFile(ctx, path.Join(current, name), ""); err != nil {
			return fmt.Errorf("remove stale skill %q: %w", name, err)
		}
	}
	return nil
}

// listContainerDirectory returns the names of the subdirectories of a directory.
func listContainerDirectory(ctx context.Context, workspace containerWorkspaceFiles, dir string) (map[string]bool, error) {
	tree, err := workspace.RequestFileTree(ctx, dir, 1)
	if err != nil {
		return nil, fmt.Errorf("list container directory %q: %w", dir, err)
	}
	names := map[string]bool{}
	if tree.Root != nil {
		for _, child := range tree.Root.Children {
			if child.IsDir {
				names[child.Name] = true
			}
		}
	}
	return names, nil
}
