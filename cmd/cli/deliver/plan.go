package deliver

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rollwright/waas/internal/build"
	"github.com/rollwright/waas/internal/ci"
	"github.com/rollwright/waas/internal/config"
	dl "github.com/rollwright/waas/internal/deliver"
	"github.com/rollwright/waas/internal/env"
	"github.com/rollwright/waas/internal/gitops"
	"github.com/rollwright/waas/internal/services"
)

// readPlan is the plan file (what waas plan prints) and its service named
// entry, rechecked against today's policy.
func readPlan(file, entry string) (*services.Plan, services.Entry, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	var p services.Plan
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, nil, fmt.Errorf("--plan %s: %w", file, err)
	}
	if !p.Deliver {
		return nil, nil, fmt.Errorf("--plan %s: the branch %s delivers nowhere", file, p.Branch)
	}
	var e services.Entry
	for _, s := range p.Services {
		if s.Name() == entry {
			e = s
		}
	}
	if e == nil {
		return nil, nil, fmt.Errorf("--plan %s: no service %q in %s", file, entry, p.Name)
	}
	if err := dl.Recheck(&p, e, ".", time.Now()); err != nil {
		return nil, nil, fmt.Errorf("--plan %s: %w", file, err)
	}
	return &p, e, nil
}

// request is the delivery of e, the service named name in the plan p,
// with the settings s: its values key (<name>-<domain>), environment and
// build configuration, its project, Dockerfile and stage, where its image is
// written (or that it writes nothing), its tests, the environment it
// promotes from (unless s says never), what an online plan decided, and
// whether it checked the pushes.
func request(c ci.Context, p *services.Plan, e services.Entry, name string, s *config.Config) (dl.Request, error) {
	r := dl.Request{Service: e.DeliveryName(), Environment: p.Name, GitRef: s.GitOps.Ref, Attempts: s.GitOps.Attempts,
		Preflighted: e.Preflighted(), NoWrite: !e.Writes(), Commit: c.Commit()}
	if r.Service == "" {
		return r, fmt.Errorf("deliver: %s has no delivery_name in the plan", name)
	}
	if s.Registry == "" {
		return r, fmt.Errorf("deliver: registry in waas.yaml, or --set registry=…, or $%s", env.ArtifactRegistry)
	}
	r.Repository = strings.TrimSuffix(s.Registry, "/") + "/" + r.Service
	b := e.Build()
	r.Image = build.Image{Dockerfile: or(b.Dockerfile, "Dockerfile"), Context: or(b.Context, "."), Target: b.Target,
		BuildArgs: b.Args, Secrets: b.Secrets}
	if ch := e.Change(); ch.Action != "" {
		r.Planned, r.Tag = &ch, p.Tag
	}
	var err error
	if e.Imports() {
		if r.Import, err = dl.ImportFrom(r.Image.Dockerfile, r.Image.BuildArgs, e.Verify()); err != nil {
			return r, fmt.Errorf("deliver: %w", err)
		}
		r.Tag = r.Import.Given.Tag
	}
	if r.Tag == "" {
		if r.Tag, err = dl.Tag(c.Run(), r.Commit); err != nil {
			return r, fmt.Errorf("deliver: %w", err)
		}
	}
	if !r.NoWrite {
		if r.Target, err = target(e["gitops"], r.Service, r.Environment); err != nil {
			return r, err
		}
	}
	pk := s.Deliver.Packages
	project := e.Project()
	settings := build.Settings{Version: project.Version, Image: project.Image, Root: ".", Directory: e.Text("directory"),
		Environment: p.Name, Configuration: p.BuildConfiguration, ArtifactDir: "dist", NuGetSources: pk.NuGetSources,
		PackageUser: pk.User, PackageToken: env.Get(env.PackageToken, "")}
	if project.Type == "nx" {
		settings.NxProject = or(project.Name, name)
	}
	if *pk.GitHub {
		if settings.PackageUser == "" {
			settings.PackageUser = c.Event().Actor
		}
		added, err := build.GitHubPackages(settings.PackageUser)
		if err != nil {
			return r, err
		}
		r.Image.Secrets = append(r.Image.Secrets, added...)
	}
	if r.Project, err = build.New(project.Type, settings); err != nil {
		return r, err
	}
	raw, _ := json.Marshal(e["tests"])
	if r.Tests, err = services.ParseTests(string(raw)); err != nil {
		return r, err
	}
	r.Scan = p.Policy.ScanFor(name, r.Environment, time.Now())
	from, err := e.PromotesFrom()
	if err != nil {
		return r, err
	}
	if from != nil && *s.Deliver.Promote {
		r.Promote = &dl.Source{Service: from.DeliveryName, Environment: from.Environment,
			Repository: strings.TrimSuffix(s.Registry, "/") + "/" + from.DeliveryName, Target: from.GitOps}
	}
	return r, nil
}

// target is where the image is written: v, the plan's "gitops", or for
// none the default for service in environment.
func target(v any, service, environment string) (gitops.Target, error) {
	if v == nil {
		return gitops.DefaultTarget(service, environment)
	}
	raw, _ := json.Marshal(v)
	var t gitops.Target
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return t, fmt.Errorf("%s is not a target: %w", raw, err)
	}
	return t, nil
}

// or is s, else def.
func or(s, def string) string {
	if s == "" {
		return def
	}
	return s
}
