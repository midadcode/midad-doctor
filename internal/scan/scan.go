// Package scan holds the types shared by every rule: a project on disk,
// a finding, and the rule interface.
package scan

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Severity ranks how serious a finding is.
type Severity int

const (
	Low Severity = iota + 1
	Medium
	High
)

func (s Severity) String() string {
	switch s {
	case High:
		return "high"
	case Medium:
		return "medium"
	case Low:
		return "low"
	}
	return "unknown"
}

// ParseSeverity turns "high", "medium" or "low" into a Severity.
func ParseSeverity(v string) (Severity, bool) {
	switch strings.ToLower(v) {
	case "high":
		return High, true
	case "medium":
		return Medium, true
	case "low":
		return Low, true
	}
	return 0, false
}

// Finding is one problem a rule found.
type Finding struct {
	RuleID   string `json:"rule"`
	Severity string `json:"severity"`
	File     string `json:"file"`
	Line     int    `json:"line,omitempty"`
	Message  string `json:"message"`
	Docs     string `json:"docs"`
}

// DocsURL is where the handbook explains a rule.
func DocsURL(id string) string {
	return "https://github.com/midadcode/laravel-handbook/blob/main/rules/en/" + id + ".md"
}

// Rule is one check. Check must only read from the project.
type Rule struct {
	ID       string
	Title    string
	Severity Severity
	Check    func(p *Project) []Finding
}

// Finding builds a Finding for this rule.
func (r Rule) Finding(sev Severity, file string, line int, msg string) Finding {
	return Finding{RuleID: r.ID, Severity: sev.String(), File: file, Line: line, Message: msg, Docs: DocsURL(r.ID)}
}

// Project is a directory that may contain a Laravel application.
type Project struct {
	Root string
}

// Path joins a slash-separated relative path onto the project root.
func (p *Project) Path(rel string) string {
	return filepath.Join(p.Root, filepath.FromSlash(rel))
}

// Read returns the file contents, or ok=false if it cannot be read.
func (p *Project) Read(rel string) ([]byte, bool) {
	b, err := os.ReadFile(p.Path(rel))
	if err != nil {
		return nil, false
	}
	return b, true
}

// Exists reports whether a file or directory exists.
func (p *Project) Exists(rel string) bool {
	_, err := os.Stat(p.Path(rel))
	return err == nil
}

var skipDirs = map[string]bool{"vendor": true, "node_modules": true, ".git": true, "storage": true}

// Find walks the project (skipping vendor, node_modules, .git and storage)
// down to maxDepth and returns slash-separated relative paths whose base name
// satisfies match. Results are sorted.
func (p *Project) Find(maxDepth int, match func(base string) bool) []string {
	var out []string
	_ = filepath.WalkDir(p.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(p.Root, path)
		if rerr != nil {
			return nil
		}
		if rel == "." {
			return nil
		}
		depth := strings.Count(filepath.ToSlash(rel), "/")
		if d.IsDir() {
			if skipDirs[d.Name()] || depth >= maxDepth {
				return filepath.SkipDir
			}
			return nil
		}
		if match(d.Name()) {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// LineOf returns the 1-based line of the byte offset in text.
func LineOf(text string, offset int) int {
	if offset < 0 || offset > len(text) {
		return 0
	}
	return strings.Count(text[:offset], "\n") + 1
}
