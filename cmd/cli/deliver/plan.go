package deliver

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/spf13/pflag"

	dl "github.com/rollwright/waas/internal/deliver"
	"github.com/rollwright/waas/internal/services"
)

// fromPlan sets each delivery flag not given from the service named entry in the plan
// file (what waas plan prints): its values key (<name>-<domain>), its
// environment and build configuration, its project, Dockerfile and stage, where its image is
// written (or that it writes nothing), its tests, the environment it promotes from (unless it sets
// "promote": false), the signing, and, when an online plan checked its
// pushes, no preflight. A flag given wins.
//
// It returns the plan and the service's entry, for the policy.
func fromPlan(fs *pflag.FlagSet, file, entry string) (*services.Plan, services.Entry, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	var p services.Plan
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, nil, fmt.Errorf("--plan %s: %w", file, err)
	}
	// The GitOps repository's waas.yaml, as the plan read it.
	if err := p.Config.Apply(fs); err != nil {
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
	asJSON := func(key string) string {
		v, ok := e[key]
		if !ok {
			return ""
		}
		b, _ := json.Marshal(v)
		return string(b)
	}
	set := [][2]string{
		{"deliver-as", e.DeliveryName()},
		{"environment", p.Name},
		{"configuration", p.BuildConfiguration},
		{"type", e.Project().Type},
		{"project-version", e.Project().Version},
		{"project-image", e.Project().Image},
		{"service-type", e.Text("service_type")},
		{"directory", e.Text("directory")},
		{"dockerfile", e.Build().Dockerfile},
		{"docker-target", e.Build().Target},
		{"context", e.Build().Context},
		{"gitops", asJSON("gitops")},
		{"tests", asJSON("tests")},
	}
	if e.Project().Type == "nx" {
		nx := e.Project().Name
		if nx == "" {
			nx = entry
		}
		set = append(set, [2]string{"nx-project", nx})
	}
	if !e.Writes() {
		set = append(set, [2]string{"write", "false"})
	}
	if e.Imports() {
		set = append(set, [2]string{"image", "true"})
		if v := e.Verify(); v != nil {
			set = append(set, [2]string{"verify-key", v.Key}, [2]string{"verify-identity", v.Identity}, [2]string{"verify-issuer", v.Issuer})
			if v.Keyless {
				set = append(set, [2]string{"verify-keyless", "true"})
			}
		}
	}
	from, err := e.PromotesFrom()
	if err != nil {
		return nil, services.Entry{}, err
	}
	if from != nil {
		gitops, _ := json.Marshal(from.GitOps)
		set = append(set, [2]string{"promote-from-service", from.DeliveryName},
			[2]string{"promote-from-environment", from.Environment}, [2]string{"promote-from-gitops", string(gitops)})
	}
	if s := p.Signing; s != nil {
		set = append(set, [2]string{"signing-key", s.Key})
		if k := s.Keyless; k != nil && k.Enabled {
			set = append(set, [2]string{"signing-keyless", "true"},
				[2]string{"signing-identity", k.Identity}, [2]string{"signing-issuer", k.Issuer})
		}
		set = append(set, [2]string{"sbom", strconv.FormatBool(s.AttestsSBOM())})
	}
	if c := e.Change(); c.Action != "" {
		b, _ := json.Marshal(c)
		set = append(set, [2]string{"planned", string(b)}, [2]string{"tag", p.Tag})
	}
	if e.Preflighted() {
		set = append(set, [2]string{"preflight", "false"})
	}
	for _, kv := range set {
		if kv[1] == "" || fs.Changed(kv[0]) {
			continue
		}
		if err := fs.Set(kv[0], kv[1]); err != nil {
			return nil, nil, fmt.Errorf("--plan %s: %s: %w", file, kv[0], err)
		}
	}
	return &p, e, nil
}
