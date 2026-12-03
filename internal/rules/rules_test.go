package rules

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/midadcode/midad-doctor/internal/scan"
)

// Every rule has testdata/<ID>/bad (must produce a finding for that rule)
// and testdata/<ID>/good (must produce none).
func TestRulesAgainstFixtures(t *testing.T) {
	for _, r := range All() {
		r := r
		t.Run(r.ID, func(t *testing.T) {
			bad := &scan.Project{Root: filepath.Join("..", "..", "testdata", r.ID, "bad")}
			good := &scan.Project{Root: filepath.Join("..", "..", "testdata", r.ID, "good")}
			found := false
			for _, f := range r.Check(bad) {
				if f.RuleID != r.ID {
					t.Errorf("finding has rule %s, want %s", f.RuleID, r.ID)
				}
				if f.Docs == "" || f.Message == "" || f.File == "" {
					t.Errorf("incomplete finding: %+v", f)
				}
				found = true
			}
			if !found {
				t.Errorf("%s: bad fixture produced no finding", r.ID)
			}
			if got := r.Check(good); len(got) != 0 {
				t.Errorf("%s: good fixture produced findings: %+v", r.ID, got)
			}
		})
	}
}

func TestRuleIDsAreUniqueAndOrdered(t *testing.T) {
	seen := map[string]bool{}
	prev := ""
	for _, r := range All() {
		if seen[r.ID] {
			t.Errorf("duplicate rule ID %s", r.ID)
		}
		seen[r.ID] = true
		if r.ID <= prev {
			t.Errorf("%s is not after %s", r.ID, prev)
		}
		prev = r.ID
		if r.Title == "" || r.Check == nil {
			t.Errorf("%s has no title or check", r.ID)
		}
	}
}

func TestPortExposed(t *testing.T) {
	cases := map[string]bool{
		"8080:80":               true,
		"0.0.0.0:8080:80":       true,
		"127.0.0.1:8080:80":     false,
		"localhost:8080:80":     false,
		"80":                    false,
		"8080:80/tcp":           true,
		"[::1]:8080:80":         false,
		"[::]:8080:80":          true,
		"192.168.1.5:3306:3306": true,
	}
	for in, want := range cases {
		if got := portExposed(in); got != want {
			t.Errorf("portExposed(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestImageIs(t *testing.T) {
	cases := []struct {
		image, name string
		want        bool
	}{
		{"redis:7-alpine", "redis", true},
		{"bitnami/redis:7", "redis", true},
		{"docker.io/library/redis", "redis", true},
		{"redis-stack:latest", "redis", true},
		{"redislabs/redisinsight", "redis", false},
		{"phpmyadmin/phpmyadmin:5", "phpmyadmin", true},
		{"registry.local:5000/team/phpmyadmin", "phpmyadmin", true},
		{"mysql:8", "redis", false},
	}
	for _, c := range cases {
		if got := imageIs(c.image, c.name); got != c.want {
			t.Errorf("imageIs(%q, %q) = %v, want %v", c.image, c.name, got, c.want)
		}
	}
}

func TestParseEnv(t *testing.T) {
	got := parseEnv("# comment\nAPP_DEBUG=true # inline\nexport KEY=\"quoted value\"\n\nBAD LINE\nEMPTY=\n")
	want := []envEntry{{"APP_DEBUG", "true", 2}, {"KEY", "quoted value", 3}, {"EMPTY", "", 6}}
	if len(got) != len(want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestEnvTrackedByGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("APP_NAME=Shop\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &scan.Project{Root: dir}
	if got := checkEnvIgnored(p); len(got) != 0 {
		t.Fatalf("untracked .env should not be flagged, got %+v", got)
	}
	run("add", "-f", ".env")
	got := checkEnvIgnored(p)
	if len(got) != 1 || got[0].RuleID != "MD-002" || got[0].Severity != "high" {
		t.Fatalf("tracked .env should give one high MD-002 finding, got %+v", got)
	}
}
