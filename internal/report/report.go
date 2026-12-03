// Package report prints findings as text or JSON.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/midadcode/midad-doctor/internal/scan"
)

// Text writes a human-readable report.
func Text(w io.Writer, root string, findings []scan.Finding) {
	if len(findings) == 0 {
		fmt.Fprintf(w, "No findings in %s\n", root)
		return
	}
	counts := map[string]int{}
	for _, f := range findings {
		loc := f.File
		if f.Line > 0 {
			loc = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		fmt.Fprintf(w, "%-6s %s  %s\n       %s\n       %s\n\n", strings.ToUpper(f.Severity), f.RuleID, loc, f.Message, f.Docs)
		counts[f.Severity]++
	}
	fmt.Fprintf(w, "%d findings (%d high, %d medium, %d low)\n", len(findings), counts["high"], counts["medium"], counts["low"])
}

// JSON writes the findings as one JSON object.
func JSON(w io.Writer, root string, findings []scan.Finding) error {
	if findings == nil {
		findings = []scan.Finding{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		Root     string         `json:"root"`
		Count    int            `json:"count"`
		Findings []scan.Finding `json:"findings"`
	}{root, len(findings), findings})
}
