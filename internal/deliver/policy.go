package deliver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/rollwright/waas/internal/build"
	"github.com/rollwright/waas/internal/policy"
	"github.com/rollwright/waas/internal/services"
)

// DefaultDockerfile is the Dockerfile a service builds from when it names
// none.
const DefaultDockerfile = "Dockerfile"

// CheckPolicy checks each service of p that changes (Work) against p's
// policy, its Dockerfile read under root, the repository's checkout, on
// today. Each service carries its findings; all of them are returned.
func CheckPolicy(p *services.Plan, root string, today time.Time) []policy.Finding {
	if p.Policy == nil {
		return nil
	}
	var all []policy.Finding
	for _, e := range p.Work() {
		fs := p.Policy.Check(Subject(e, p.Name, p.BuildConfiguration, root), today)
		e.SetFindings(fs)
		all = append(all, fs...)
	}
	return all
}

// Subject is entry e's delivery to environment, as the policy checks it:
// its Dockerfile under root, its stage, and the build arguments its
// project gives the image.
func Subject(e services.Entry, environment, configuration, root string) policy.Subject {
	path := e.Text("dockerfile")
	if path == "" {
		path = DefaultDockerfile
	}
	d := policy.Dockerfile{Path: path, Target: e.Text("docker_target")}
	d.Content, d.Err = os.ReadFile(filepath.Join(root, path))
	nx := e.Text("nx_project")
	if nx == "" {
		nx = e.Name()
	}
	s := build.Settings{Directory: e.Text("directory"), Environment: environment, Configuration: configuration, NxProject: nx}
	if pr, err := build.New(e.Project().Type, s); err == nil {
		d.Args = pr.BuildArgs()
	}
	return policy.Subject{Service: e.Name(), Environment: environment, Dockerfile: d}
}

// Recheck checks e, a service of p, again, as a delivery from the plan is
// about to build it: an error naming each denial. The plan checked the
// same commit; this holds when a delivery runs without its plan's check.
func Recheck(p *services.Plan, e services.Entry, root string, today time.Time) error {
	if p.Policy == nil {
		return nil
	}
	var denied []string
	for _, f := range p.Policy.Check(Subject(e, p.Name, p.BuildConfiguration, root), today) {
		if f.OnViolation == policy.Deny {
			denied = append(denied, f.Message)
		}
	}
	if len(denied) == 0 {
		return nil
	}
	return fmt.Errorf("the policy denies %s:\n  - %s", e.Name(), strings.Join(denied, "\n  - "))
}
