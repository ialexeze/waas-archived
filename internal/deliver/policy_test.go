package deliver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rollwright/waas/internal/policy"
	"github.com/rollwright/waas/internal/services"
)

// Recheck reads the service's own Dockerfile and stage, with the build
// arguments its project gives the image, and fails only on a denial.
func TestRecheck(t *testing.T) {
	root := t.TempDir()
	dockerfile := "ARG SERVICE_DIR\nFROM mcr.microsoft.com/dotnet/aspnet:8.0 AS ok\nFROM node:${SERVICE_DIR} AS web\n"
	if err := os.WriteFile(filepath.Join(root, "web.Dockerfile"), []byte(dockerfile), 0o644); err != nil {
		t.Fatal(err)
	}
	e := services.Entry{"name": "web", "dockerfile": "web.Dockerfile", "docker_target": "web",
		"directory": "20", "project": map[string]any{"type": "dotnet"}}
	p := &services.Plan{Policy: &policy.Policy{OnViolation: policy.Deny,
		BaseImages: &policy.BaseImageRule{Allow: []policy.Allowed{{Image: "mcr.microsoft.com/dotnet/aspnet"}}}}}
	p.Name = "production"
	err := Recheck(p, e, root, time.Now())
	if err == nil || !strings.Contains(err.Error(), "web.Dockerfile:3 FROM node:20") {
		t.Errorf("err = %v", err)
	}
	e["docker_target"] = "ok"
	if err := Recheck(p, e, root, time.Now()); err != nil {
		t.Errorf("allowed stage: %v", err)
	}
	p.Policy.OnViolation = policy.Warn
	e["docker_target"] = "web"
	if err := Recheck(p, e, root, time.Now()); err != nil {
		t.Errorf("a warning fails: %v", err)
	}
}
