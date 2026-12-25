package shared

import (
	"context"
	"errors"
	"testing"
)

type fakeProfileValidator map[string]string

func (f fakeProfileValidator) ValidateRemoteDockerProfile(_ context.Context, id string) (string, error) {
	if executorID, ok := f[id]; ok {
		return executorID, nil
	}
	return "", ErrExecutorPreferenceInvalid
}

// @covers AC-OFFICE-REMOTE-DOCKER-001.7
func TestValidateExecutorPreference(t *testing.T) {
	validator := fakeProfileValidator{"shared": "exec-1"}
	for raw, valid := range map[string]bool{
		"": true, "{}": true, `{"type":"local_pc"}`: true, `{"type":"local_docker","image":"x"}`: true,
		`{"type":"remote_docker","executor_profile_id":"shared"}`:  true,
		`{"type":"remote_docker"}`:                                 false,
		`{"type":"remote_docker","executor_profile_id":"missing"}`: false,
		`{"type":"local_pc","executor_profile_id":"shared"}`:       false,
	} {
		err := ValidateExecutorPreference(context.Background(), validator, raw)
		if valid != (err == nil) || (err != nil && !errors.Is(err, ErrExecutorPreferenceInvalid)) {
			t.Errorf("%s: err = %v, want valid %v", raw, err, valid)
		}
	}
	err := ValidateExecutorPreference(context.Background(), nil, `{"type":"remote_docker","executor_profile_id":"shared"}`)
	if err == nil {
		t.Error("a profile was accepted without a validator")
	}
}
