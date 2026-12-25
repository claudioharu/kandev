package shared

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// ExecutorTypeRemoteDocker is the Office executor type that needs a profile.
// The profile names the host, so the type alone cannot launch.
const ExecutorTypeRemoteDocker = "remote_docker"

// ErrExecutorPreferenceInvalid reports an executor selection that cannot launch.
var ErrExecutorPreferenceInvalid = errors.New("invalid executor preference")

// ErrExecutorProfileByAgent reports an agent that tried to select a profile.
// A profile gives access to a host and its credentials, so a person selects it.
var ErrExecutorProfileByAgent = fmt.Errorf("%w: an agent cannot select an executor profile", ErrForbidden)

// ExecutorProfileValidator checks an executor profile for Office use.
type ExecutorProfileValidator interface {
	// ValidateRemoteDockerProfile returns the parent executor ID of a shared
	// remote Docker profile, or an error that wraps ErrExecutorPreferenceInvalid.
	ValidateRemoteDockerProfile(ctx context.Context, profileID string) (string, error)
}

type executorPreference struct {
	Type              string `json:"type"`
	ExecutorProfileID string `json:"executor_profile_id,omitempty"`
}

// parseExecutorPreference treats malformed data as no selection, as launch does.
func parseExecutorPreference(raw string) executorPreference {
	var preference executorPreference
	if raw == "" || json.Unmarshal([]byte(raw), &preference) != nil {
		return executorPreference{}
	}
	return preference
}

// EncodeExecutorPreference builds the stored form of an executor selection.
func EncodeExecutorPreference(executorType, profileID string) (string, error) {
	if executorType == "" && profileID == "" {
		return "{}", nil
	}
	data, err := json.Marshal(executorPreference{Type: executorType, ExecutorProfileID: profileID})
	return string(data), err
}

// SelectsExecutorProfile reports whether a stored preference names a profile.
func SelectsExecutorProfile(raw string) bool {
	return parseExecutorPreference(raw).ExecutorProfileID != ""
}

// ResolveRemoteDockerExecutor returns the executor that owns a selected profile.
func ResolveRemoteDockerExecutor(
	ctx context.Context, validator ExecutorProfileValidator, profileID string,
) (string, error) {
	if profileID == "" {
		return "", fmt.Errorf("%w: remote Docker requires an executor profile", ErrExecutorPreferenceInvalid)
	}
	if validator == nil {
		return "", errors.New("executor profile validation is not configured")
	}
	return validator.ValidateRemoteDockerProfile(ctx, profileID)
}

// ValidateExecutorPreference checks a stored preference before it is saved.
func ValidateExecutorPreference(ctx context.Context, validator ExecutorProfileValidator, raw string) error {
	preference := parseExecutorPreference(raw)
	if preference.Type == ExecutorTypeRemoteDocker {
		_, err := ResolveRemoteDockerExecutor(ctx, validator, preference.ExecutorProfileID)
		return err
	}
	if preference.ExecutorProfileID != "" {
		return fmt.Errorf("%w: only remote Docker accepts an executor profile", ErrExecutorPreferenceInvalid)
	}
	return nil
}
