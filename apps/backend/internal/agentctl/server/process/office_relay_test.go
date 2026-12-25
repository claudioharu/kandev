package process

import (
	"slices"
	"testing"

	"github.com/kandev/kandev/internal/agentctl/server/config"
)

// @covers AC-OFFICE-REMOTE-DOCKER-002.5
func TestOfficeRelayAddressSurvivesAgentConfiguration(t *testing.T) {
	const unreachable = "KANDEV_API_URL=http://localhost:38429/api/v1"
	const relay = "KANDEV_API_URL=http://127.0.0.1:41001/office-relay/api/v1"
	for _, enabled := range []bool{true, false} {
		cfg, err := (&config.Config{}).NewInstanceConfig(41001, &config.InstanceOverrides{
			WorkDir: t.TempDir(), OfficeAPIRelay: enabled, Env: []string{unreachable},
		})
		if err != nil {
			t.Fatal(err)
		}
		want, reject := relay, unreachable
		if !enabled {
			want, reject = unreachable, relay
		}
		check := func(stage string) {
			t.Helper()
			if !slices.Contains(cfg.AgentEnv, want) || slices.Contains(cfg.AgentEnv, reject) {
				t.Fatalf("relay enabled=%v, %s: agent environment does not use %q", enabled, stage, want)
			}
		}
		check("creation")
		mgr := NewManager(cfg, newTestLogger(t))
		err = mgr.Configure("echo", nil, false, map[string]string{"KANDEV_API_URL": "http://localhost:38429/api/v1"}, "", nil, false)
		if err != nil {
			t.Fatal(err)
		}
		check("configuration")
	}
}
