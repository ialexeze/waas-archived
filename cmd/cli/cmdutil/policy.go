package cmdutil

import (
	"strings"

	"github.com/rollwright/waas/internal/ci"
	"github.com/rollwright/waas/internal/policy"
)

// ReportPolicy shows the policy's findings on c's run: each as an
// annotation, warnings as warnings and denials as errors, and all of them in
// a "Policy" section of the summary. None, nothing.
func ReportPolicy(c ci.Context, fs []policy.Finding) error {
	if len(fs) == 0 {
		return nil
	}
	var b strings.Builder
	b.WriteString("### Policy\n\n")
	for _, f := range fs {
		level, mark := ci.Warning, "⚠️"
		if f.OnViolation == policy.Deny {
			level, mark = ci.Error, "❌"
		}
		if err := c.Annotate(level, "Policy: "+f.Rule, f.Message); err != nil {
			return err
		}
		b.WriteString("- ")
		b.WriteString(mark)
		b.WriteString(" `")
		b.WriteString(f.Rule)
		b.WriteString("` ")
		b.WriteString(f.Message)
		b.WriteString("\n")
	}
	return c.Summary(b.String())
}
