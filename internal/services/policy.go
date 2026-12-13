package services

import (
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

// parseRule reads what every rule has: on_violation, and each
// environment's.
func parseRule(o object) policy.Rule {
	r := policy.Rule{OnViolation: onViolation(o, "on_violation")}
	envs, ok := o.Object("environments", "an object of environments")
	if !ok {
		return r
	}
	r.Environments = map[string]policy.Environment{}
	for _, name := range envs.Keys() {
		if e, ok := envs.Object(name, "an object: {on_violation: ...}"); ok {
			r.Environments[name] = policy.Environment{OnViolation: onViolation(e, "on_violation")}
		}
	}
	return r
}

// onViolation is the on_violation at key, one of policy.Values.
func onViolation(o object, key string) policy.OnViolation {
	v := policy.OnViolation(o.Text(key))
	if v != "" && !v.Valid() {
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
