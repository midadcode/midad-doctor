package rules

import (
	"sort"

	"github.com/midadcode/midad-doctor/internal/scan"
)

// Run executes the given rules against a project and returns the findings,
// highest severity first, then by rule ID, file and line.
func Run(p *scan.Project, list []scan.Rule) []scan.Finding {
	var out []scan.Finding
	for _, r := range list {
		out = append(out, r.Check(p)...)
	}
	rank := func(s string) int {
		v, _ := scan.ParseSeverity(s)
		return int(v)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if rank(a.Severity) != rank(b.Severity) {
			return rank(a.Severity) > rank(b.Severity)
		}
		if a.RuleID != b.RuleID {
			return a.RuleID < b.RuleID
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
	return out
}
