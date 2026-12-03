package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func fixture(id, kind string) string {
	return filepath.Join("..", "..", "testdata", id, kind)
}

func TestExitCodes(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"high finding fails by default", []string{fixture("MD-004", "bad")}, 1},
		{"clean project passes", []string{fixture("MD-004", "good")}, 0},
		{"medium is ignored at default threshold", []string{fixture("MD-003", "bad")}, 0},
		{"medium fails with --fail-on medium", []string{"--fail-on", "medium", fixture("MD-003", "bad")}, 1},
		{"--fail-on none never fails", []string{"--fail-on", "none", fixture("MD-004", "bad")}, 0},
		{"bad flag value", []string{"--fail-on", "critical", "."}, 2},
		{"bad format", []string{"--format", "xml", "."}, 2},
		{"missing directory", []string{"does-not-exist"}, 2},
		{"too many paths", []string{"a", "b"}, 2},
	}
	for _, c := range cases {
		var out, errb bytes.Buffer
		if got := run(c.args, &out, &errb); got != c.want {
			t.Errorf("%s: exit %d, want %d\nstdout: %s\nstderr: %s", c.name, got, c.want, out.String(), errb.String())
		}
	}
}

func TestJSONOutput(t *testing.T) {
	var out, errb bytes.Buffer
	run([]string{"--format", "json", fixture("MD-008", "bad")}, &out, &errb)
	var doc struct {
		Count    int `json:"count"`
		Findings []struct {
			Rule     string `json:"rule"`
			Severity string `json:"severity"`
			File     string `json:"file"`
			Docs     string `json:"docs"`
		} `json:"findings"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out.String())
	}
	if doc.Count != 2 || len(doc.Findings) != 2 {
		t.Fatalf("want 2 findings, got %d: %s", doc.Count, out.String())
	}
	for _, f := range doc.Findings {
		if f.Rule != "MD-008" || f.Severity != "high" || !strings.HasSuffix(f.Docs, "/rules/en/MD-008.md") {
			t.Errorf("unexpected finding %+v", f)
		}
	}
}

func TestCleanJSONHasEmptyList(t *testing.T) {
	var out, errb bytes.Buffer
	run([]string{"--format", "json", fixture("MD-004", "good")}, &out, &errb)
	if !strings.Contains(out.String(), `"findings": []`) {
		t.Errorf("expected an empty findings list, got %s", out.String())
	}
}

func TestListRulesAndVersion(t *testing.T) {
	var out, errb bytes.Buffer
	if got := run([]string{"--list-rules"}, &out, &errb); got != 0 {
		t.Fatalf("exit %d", got)
	}
	if !strings.Contains(out.String(), "MD-001") || !strings.Contains(out.String(), "MD-010") {
		t.Errorf("rule list incomplete: %s", out.String())
	}
	out.Reset()
	run([]string{"--version"}, &out, &errb)
	if !strings.HasPrefix(out.String(), "midad-doctor ") {
		t.Errorf("unexpected version output %q", out.String())
	}
}
