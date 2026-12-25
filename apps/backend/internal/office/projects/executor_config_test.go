package projects

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/kandev/kandev/internal/common/logger"
	"github.com/kandev/kandev/internal/office/shared"
)

type memoryProjects struct {
	Repository
	stored map[string]Project
}

func (m *memoryProjects) CreateProject(_ context.Context, p *Project) error {
	p.ID = "p-1"
	m.stored[p.ID] = *p
	return nil
}

func (m *memoryProjects) GetProject(_ context.Context, id string) (*Project, error) {
	p, ok := m.stored[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return &p, nil
}

func (m *memoryProjects) UpdateProject(_ context.Context, p *Project) error {
	m.stored[p.ID] = *p
	return nil
}

type fakeProfileValidator map[string]string

func (f fakeProfileValidator) ValidateRemoteDockerProfile(_ context.Context, id string) (string, error) {
	if executorID, ok := f[id]; ok {
		return executorID, nil
	}
	return "", shared.ErrExecutorPreferenceInvalid
}

// @covers AC-OFFICE-REMOTE-DOCKER-001.7
// @covers AC-OFFICE-REMOTE-DOCKER-001.8
func TestProjectWritesValidateExecutorProfile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	log, err := logger.NewLogger(logger.LoggingConfig{Level: "error", Format: "json"})
	if err != nil {
		t.Fatal(err)
	}
	repo := &memoryProjects{stored: map[string]Project{}}
	svc := NewProjectService(repo, log, nil)
	svc.SetExecutorProfileValidator(fakeProfileValidator{"shared": "exec-1"})
	handler := NewHandler(svc)
	body := func(profile string) string {
		return `{"name":"P","executor_config":"{\"type\":\"remote_docker\",\"executor_profile_id\":\"` + profile + `\"}"}`
	}
	call := func(asAgent bool, method, path, payload string) int {
		router := gin.New()
		router.Use(func(c *gin.Context) {
			if asAgent {
				c.Set("agent_caller", struct{}{})
			}
		})
		router.POST("/ws/:wsId/projects", handler.createProject)
		router.PATCH("/projects/:id", handler.updateProject)
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rec, req)
		return rec.Code
	}
	for _, tc := range []struct {
		name         string
		asAgent      bool
		method, path string
		profile      string
		want         int
	}{
		{"create missing", false, http.MethodPost, "/ws/w/projects", "missing", http.StatusBadRequest},
		{"create as agent", true, http.MethodPost, "/ws/w/projects", "shared", http.StatusForbidden},
		{"create", false, http.MethodPost, "/ws/w/projects", "shared", http.StatusCreated},
		{"update missing", false, http.MethodPatch, "/projects/p-1", "missing", http.StatusBadRequest},
		{"update as agent", true, http.MethodPatch, "/projects/p-1", "other", http.StatusForbidden},
	} {
		if got := call(tc.asAgent, tc.method, tc.path, body(tc.profile)); got != tc.want {
			t.Errorf("%s: status = %d, want %d", tc.name, got, tc.want)
		}
	}
	if got := repo.stored["p-1"].ExecutorConfig; !strings.Contains(got, `"shared"`) {
		t.Fatalf("rejected update changed the project: %s", got)
	}
}
