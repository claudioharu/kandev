package officerelay

import "testing"

// @covers AC-OFFICE-REMOTE-DOCKER-002.8
func TestAllowedPath(t *testing.T) {
	for path, want := range map[string]bool{
		"/api/v1/office/runtime/tasks":              true,
		"/api/v1/office/agents/a-1/memory":          true,
		"/api/v1/tasks/t-1/documents":               true,
		"/api/v1/tasks/t-1/documents/plan":          true,
		"/api/v1/tasks/t-1/documents/plan/upload":   true,
		"/api/v1/tasks/t-1":                         false,
		"/api/v1/tasks//documents":                  false,
		"/api/v1/tasks/t-1/documentsx":              false,
		"/api/v1/executors":                         false,
		"/api/v1/office":                            false,
		"/api/v1/office/../executors":               false,
		"/api/v1/tasks/t-1/documents/../../../auth": false,
		"/api/v1/office//runtime/tasks":             false,
		"/api/v1/office/%2e%2e/executors":           false,
		"/api/v1/office/labels/needs%20review":      true,
		"/api/v1/office/labels/50%25":               true,
		"/api/v1/office/labels/a%2Fb":               false,
		"/api/v1/office/labels/a%5Cb":               false,
		"/api/v1/office/labels/%zz":                 false,
		"/api/v1/office/runtime/tasks?x=1":          false,
		`/api/v1/office/..\executors`:               false,
		"":                                          false,
	} {
		if got := AllowedPath(path); got != want {
			t.Errorf("AllowedPath(%q) = %v, want %v", path, got, want)
		}
	}
}
