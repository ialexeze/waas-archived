package services

import (
	"regexp"
	"slices"
	"strings"

	"github.com/rollwright/waas/internal/policy"
)

// parsePolicy reads "policy", the platform's rules (package policy): each
// on_violation one of policy.Values, each allowed image a reference without
// a tag, each version a constraint, each exception naming a rule, with a
// reason and an until date. nil when unset.
func parsePolicy(root object) *policy.Policy {
	po, ok := root.Object("policy", "an object of rules")
	if !ok {
		return nil
	}
	p := &policy.Policy{OnViolation: onViolation(po, "on_violation")}
	if bo, ok := po.Object(policy.BaseImages, "an object: {allow: [...]}"); ok {
		r := &policy.BaseImageRule{Rule: parseRule(bo)}
		for _, a := range bo.Objects("allow", "a list of images", "an object: {image: ..., version: ...}") {
			allowed := policy.Allowed{Image: a.Text("image"), Version: a.Text("version")}
			checkAllowedImage(a, allowed.Image)
			if a.Has("version") {
				if _, err := policy.ParseConstraint(allowed.Version); err != nil {
					a.add("%s: %v", a.path("version"), err)
				}
			}
			r.Allow = append(r.Allow, allowed)
		}
		if len(r.Allow) == 0 {
			bo.add("%s must list at least one image", bo.path("allow"))
		}
		p.BaseImages = r
	}
	if so, ok := po.Object(policy.ImageScan, "an object: {on_violation: ...}"); ok {
		p.ImageScan = parseImageScan(so)
	}
	if so, ok := po.Object(policy.Signing, "an object: {on_violation: ..., sbom: true}"); ok {
		p.Signing = &policy.SigningRule{Rule: parseRule(so), SBOM: so.Bool("sbom")}
	}
	for _, e := range po.Objects("exceptions", "a list", "an object: {service, rule, reason, until}") {
		x := policy.Exception{Service: e.Text("service"), Rule: e.Text("rule"), Reason: e.Text("reason"), Until: e.Text("until")}
		if x.Service == "" {
			e.add("%s is missing its service", e.At)
		}
		if !slices.Contains(policy.Rules, x.Rule) {
			e.add("%s must be a rule: %s", e.path("rule"), strings.Join(policy.Rules, ", "))
		}
		if x.Reason == "" {
			e.add("%s is missing its reason: why the service is excused", e.At)
		}
		if _, err := policy.ParseDate(x.Until); err != nil {
			e.add("%s: %v; an exception ends", e.path("until"), err)
		}
		p.Exceptions = append(p.Exceptions, x)
	}
	return p
}

// parseImageScan reads image_scan: a Trivy release (vX.Y.Z), severities
// Trivy knows, and ignore files inside the GitOps repository.
func parseImageScan(o object) *policy.ImageScanRule {
	r := &policy.ImageScanRule{Rule: parseRule(o), Trivy: o.Text("trivy"), IgnoreUnfixed: o.Bool("ignore_unfixed")}
	if r.Trivy != "" && !trivyRelease.MatchString(r.Trivy) {
		o.add("%s: %q must be a Trivy release, such as v0.77.0", o.path("trivy"), r.Trivy)
	}
	for _, sev := range o.Texts("severity", "a list: [CRITICAL, HIGH]") {
		if !slices.Contains(policy.Severities, sev) {
			o.add("%s: %q must be one of %s", o.path("severity"), sev, strings.Join(policy.Severities, ", "))
			continue
		}
		r.Severity = append(r.Severity, sev)
	}
	files := o.TextMap("ignore_files", "an object of each service's ignore file")
	for _, service := range sortedKeys(files) {
		clean, err := policy.CleanIgnoreFile(files[service])
		if err != nil {
			o.add("%s.%s: %v", o.path("ignore_files"), service, err)
			continue
		}
		if r.IgnoreFiles == nil {
			r.IgnoreFiles = map[string]string{}
		}
		r.IgnoreFiles[service] = clean
	}
	return r
}

// trivyRelease is a Trivy release's tag.
var trivyRelease = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// parseRule reads what every rule has: on_violation, each environment's,
// and each service's.
func parseRule(o object) policy.Rule {
	r := policy.Rule{OnViolation: onViolation(o, "on_violation")}
	if envs, ok := o.Object("environments", "an object of environments"); ok {
		r.Environments = map[string]policy.Environment{}
		for _, name := range envs.Keys() {
			if e, ok := envs.Object(name, "an object: {on_violation: ...}"); ok {
				r.Environments[name] = policy.Environment{OnViolation: onViolation(e, "on_violation")}
			}
		}
	}
	if svcs, ok := o.Object("services", "an object of services, by their names in this file"); ok {
		r.Services = map[string]policy.Service{}
		for _, name := range svcs.Keys() {
			if s, ok := svcs.Object(name, "an object: {on_violation: ...}"); ok {
				r.Services[name] = policy.Service{OnViolation: onViolation(s, "on_violation")}
			}
		}
	}
	return r
}

// onViolation is the on_violation at key, one of policy.Values. An unquoted
// off reads as false in YAML 1.1, as the file is read: false is off.
func onViolation(o object, key string) policy.OnViolation {
	b, isBool := o.Raw(key).(bool)
	if isBool && !b {
		return policy.Off
	}
	v := policy.OnViolation("")
	if !isBool {
		v = policy.OnViolation(o.Text(key))
	}
	if isBool || (v != "" && !v.Valid()) {
		names := make([]string, len(policy.Values))
		for i, ok := range policy.Values {
			names[i] = string(ok)
		}
		o.add("%s must be %s", o.path(key), strings.Join(names, ", "))
	}
	return v
}

// checkAllowedImage checks an allowed image: set, and without a tag or a
// digest (the version says which tags).
func checkAllowedImage(o object, image string) {
	name := strings.TrimSuffix(image, "/*")
	switch {
	case image == "":
		o.add("%s is missing its image", o.At)
	case strings.Contains(name, "@") || strings.LastIndex(name, ":") > strings.LastIndex(name, "/"):
		o.add("%s: %q has a tag or digest; name the image alone, and its versions in version", o.path("image"), image)
	case strings.Contains(name, "*"):
		o.add("%s: %q: a pattern is a prefix ending in /*", o.path("image"), image)
	}
}
