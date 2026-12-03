// Package rules holds the checks midad-doctor runs. Each rule has a stable ID
// that matches a page in the laravel-handbook repository.
package rules

import (
	"encoding/json"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	"github.com/midadcode/midad-doctor/internal/scan"
)

// All returns every rule, ordered by ID.
func All() []scan.Rule {
	list := []scan.Rule{md001, md002, md003, md004, md005, md006, md007, md008, md009, md010}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

// MD-001: APP_DEBUG enabled in a production setup.
var md001 = scan.Rule{ID: "MD-001", Title: "APP_DEBUG is enabled in a production configuration", Severity: scan.High}

// MD-002: .env is tracked or not ignored.
var md002 = scan.Rule{ID: "MD-002", Title: ".env is committed or not ignored by git", Severity: scan.High}

// MD-003: APP_KEY committed.
var md003 = scan.Rule{ID: "MD-003", Title: "APP_KEY is committed to the repository", Severity: scan.Medium}

// MD-004: phpMyAdmin published.
var md004 = scan.Rule{ID: "MD-004", Title: "phpMyAdmin is published on all network interfaces", Severity: scan.High}

// MD-005: Redis exposed or without a password.
var md005 = scan.Rule{ID: "MD-005", Title: "Redis is published on all interfaces or has no password", Severity: scan.High}

// MD-006: database password reuse.
var md006 = scan.Rule{ID: "MD-006", Title: "The database root and application passwords are the same or empty", Severity: scan.Medium}

// MD-007: wildcard CORS.
var md007 = scan.Rule{ID: "MD-007", Title: "CORS allows every origin", Severity: scan.Medium}

// MD-008: wildcard CSRF exception.
var md008 = scan.Rule{ID: "MD-008", Title: "CSRF protection is switched off for every route", Severity: scan.High}

// MD-009: dev-branch dependencies.
var md009 = scan.Rule{ID: "MD-009", Title: "A required package is pinned to a development branch", Severity: scan.Medium}

// MD-010: no dependency audit in CI.
var md010 = scan.Rule{ID: "MD-010", Title: "No composer audit step found in CI", Severity: scan.Low}

func init() {
	md001.Check = checkAppDebug
	md002.Check = checkEnvIgnored
	md003.Check = checkAppKey
	md004.Check = checkPhpMyAdmin
	md005.Check = checkRedis
	md006.Check = checkDBPasswords
	md007.Check = checkCORS
	md008.Check = checkCSRF
	md009.Check = checkDevDependencies
	md010.Check = checkAudit
}

func productionEnvFiles(p *scan.Project) []string {
	return p.Find(2, isProductionEnvFile)
}

func checkAppDebug(p *scan.Project) []scan.Finding {
	var out []scan.Finding
	for _, rel := range productionEnvFiles(p) {
		data, _ := p.Read(rel)
		for _, e := range parseEnv(string(data)) {
			if e.Key == "APP_DEBUG" && isTruthy(e.Value) {
				out = append(out, md001.Finding(scan.High, rel, e.Line, "APP_DEBUG is true in a production env file. Set it to false."))
			}
		}
	}
	for _, rel := range composeFiles(p) {
		for _, svc := range loadCompose(p, rel) {
			if v, ok := svc.Env["APP_DEBUG"]; ok && isTruthy(v) {
				out = append(out, md001.Finding(scan.High, rel, svc.Line, "Service "+svc.Name+" sets APP_DEBUG to true. Production must use false."))
			}
		}
	}
	return out
}

// envIgnoredPatterns are the .gitignore lines that cover a root .env file.
var envIgnoredPatterns = map[string]bool{".env": true, "/.env": true, ".env*": true, "/.env*": true, "*.env": true}

func gitignoreCoversEnv(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if envIgnoredPatterns[strings.TrimSpace(strings.TrimSuffix(line, "\r"))] {
			return true
		}
	}
	return false
}

func checkEnvIgnored(p *scan.Project) []scan.Finding {
	if !p.Exists(".env") {
		return nil
	}
	if p.Exists(".git") {
		cmd := exec.Command("git", "-C", p.Root, "ls-files", "--error-unmatch", ".env")
		if err := cmd.Run(); err == nil {
			return []scan.Finding{md002.Finding(scan.High, ".env", 0, ".env is tracked by git. Remove it from the index and rotate every secret in it.")}
		}
		return nil
	}
	ignore, _ := p.Read(".gitignore")
	if !gitignoreCoversEnv(string(ignore)) {
		return []scan.Finding{md002.Finding(scan.Medium, ".gitignore", 0, ".env exists but .gitignore does not list it. Add .env before the first commit.")}
	}
	return nil
}

func checkAppKey(p *scan.Project) []scan.Finding {
	var out []scan.Finding
	files := p.Find(2, func(b string) bool { return b == ".env.example" || isProductionEnvFile(b) })
	for _, rel := range files {
		data, _ := p.Read(rel)
		for _, e := range parseEnv(string(data)) {
			if e.Key == "APP_KEY" && e.Value != "" && !isInterpolated(e.Value) {
				out = append(out, md003.Finding(scan.Medium, rel, e.Line, "APP_KEY has a value in a file that is committed. Keep it empty here and generate one per environment."))
			}
		}
	}
	for _, rel := range composeFiles(p) {
		for _, svc := range loadCompose(p, rel) {
			if v, ok := svc.Env["APP_KEY"]; ok && v != "" && !isInterpolated(v) {
				out = append(out, md003.Finding(scan.Medium, rel, svc.Line, "Service "+svc.Name+" has a literal APP_KEY. Read it from the environment instead."))
			}
		}
	}
	return out
}

func checkPhpMyAdmin(p *scan.Project) []scan.Finding {
	var out []scan.Finding
	for _, rel := range composeFiles(p) {
		for _, svc := range loadCompose(p, rel) {
			if !imageIs(svc.Image, "phpmyadmin") {
				continue
			}
			for _, port := range svc.Ports {
				if portExposed(port) {
					out = append(out, md004.Finding(scan.High, rel, svc.Line, "phpMyAdmin ("+svc.Name+") publishes port "+port+" on every interface. Bind it to 127.0.0.1 or remove it from production."))
					break
				}
			}
		}
	}
	return out
}

func checkRedis(p *scan.Project) []scan.Finding {
	var out []scan.Finding
	for _, rel := range composeFiles(p) {
		for _, svc := range loadCompose(p, rel) {
			if !imageIs(svc.Image, "redis") {
				continue
			}
			for _, port := range svc.Ports {
				if portExposed(port) {
					out = append(out, md005.Finding(scan.High, rel, svc.Line, "Redis ("+svc.Name+") publishes port "+port+" on every interface. Bind it to 127.0.0.1 and set a password."))
					break
				}
			}
		}
	}
	for _, rel := range productionEnvFiles(p) {
		data, _ := p.Read(rel)
		for _, e := range parseEnv(string(data)) {
			if e.Key == "REDIS_PASSWORD" && (e.Value == "" || strings.EqualFold(e.Value, "null")) {
				out = append(out, md005.Finding(scan.Medium, rel, e.Line, "REDIS_PASSWORD is empty or null in a production env file."))
			}
		}
	}
	return out
}

func checkDBPasswords(p *scan.Project) []scan.Finding {
	var out []scan.Finding
	for _, rel := range composeFiles(p) {
		for _, svc := range loadCompose(p, rel) {
			root, hasRoot := svc.Env["MYSQL_ROOT_PASSWORD"]
			user, hasUser := svc.Env["MYSQL_PASSWORD"]
			if v, ok := svc.Env["MYSQL_ALLOW_EMPTY_PASSWORD"]; ok && isTruthy(v) {
				out = append(out, md006.Finding(scan.High, rel, svc.Line, "Service "+svc.Name+" allows an empty MySQL root password."))
			}
			if hasRoot && root == "" {
				out = append(out, md006.Finding(scan.High, rel, svc.Line, "Service "+svc.Name+" has an empty MYSQL_ROOT_PASSWORD."))
			}
			if hasRoot && hasUser && root != "" && root == user && !isInterpolated(root) {
				out = append(out, md006.Finding(scan.Medium, rel, svc.Line, "Service "+svc.Name+" uses the same literal value for MYSQL_ROOT_PASSWORD and MYSQL_PASSWORD."))
			}
		}
	}
	for _, rel := range p.Find(2, isEnvFile) {
		data, _ := p.Read(rel)
		values := map[string]envEntry{}
		for _, e := range parseEnv(string(data)) {
			values[e.Key] = e
		}
		app, hasApp := values["DB_PASSWORD"]
		for _, key := range []string{"DB_ROOT_PASSWORD", "MYSQL_ROOT_PASSWORD"} {
			root, ok := values[key]
			if ok && hasApp && root.Value != "" && root.Value == app.Value && !isInterpolated(root.Value) {
				out = append(out, md006.Finding(scan.Medium, rel, root.Line, key+" has the same value as DB_PASSWORD."))
			}
		}
	}
	return out
}

var (
	corsOrigins     = regexp.MustCompile(`(?s)['"]allowed_origins['"]\s*=>\s*\[([^\]]*)\]`)
	corsCredentials = regexp.MustCompile(`['"]supports_credentials['"]\s*=>\s*true`)
	starString      = regexp.MustCompile(`['"]\*['"]`)
)

func checkCORS(p *scan.Project) []scan.Finding {
	data, ok := p.Read("config/cors.php")
	if !ok {
		return nil
	}
	text := string(data)
	m := corsOrigins.FindStringSubmatchIndex(text)
	if m == nil || !starString.MatchString(text[m[2]:m[3]]) {
		return nil
	}
	line := scan.LineOf(text, m[0])
	if corsCredentials.MatchString(text) {
		return []scan.Finding{md007.Finding(scan.High, "config/cors.php", line, "allowed_origins contains * and supports_credentials is true. List the exact origins.")}
	}
	return []scan.Finding{md007.Finding(scan.Medium, "config/cors.php", line, "allowed_origins contains *. List the exact origins your frontends use.")}
}

var csrfExcept = []*regexp.Regexp{
	regexp.MustCompile(`(?s)\$except\s*=\s*\[([^\]]*)\]`),
	regexp.MustCompile(`(?s)validateCsrfTokens\s*\(\s*except\s*:\s*\[([^\]]*)\]`),
}

func checkCSRF(p *scan.Project) []scan.Finding {
	var out []scan.Finding
	for _, rel := range []string{"app/Http/Middleware/VerifyCsrfToken.php", "bootstrap/app.php"} {
		data, ok := p.Read(rel)
		if !ok {
			continue
		}
		text := string(data)
		for _, re := range csrfExcept {
			for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
				if starString.MatchString(text[m[2]:m[3]]) {
					out = append(out, md008.Finding(scan.High, rel, scan.LineOf(text, m[0]), "The CSRF except list contains *, which turns CSRF protection off for every route."))
				}
			}
		}
	}
	return out
}

func checkDevDependencies(p *scan.Project) []scan.Finding {
	data, ok := p.Read("composer.json")
	if !ok {
		return nil
	}
	var doc struct {
		Require          map[string]string `json:"require"`
		MinimumStability string            `json:"minimum-stability"`
		PreferStable     bool              `json:"prefer-stable"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil
	}
	text := string(data)
	var out []scan.Finding
	names := make([]string, 0, len(doc.Require))
	for name := range doc.Require {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		v := doc.Require[name]
		if strings.HasPrefix(v, "dev-") || strings.HasSuffix(v, "-dev") || strings.Contains(v, "@dev") {
			line := scan.LineOf(text, strings.Index(text, `"`+name+`"`))
			out = append(out, md009.Finding(scan.Medium, "composer.json", line, name+" is required as "+v+", a development branch. Use a tagged release."))
		}
	}
	if strings.EqualFold(doc.MinimumStability, "dev") {
		line := scan.LineOf(text, strings.Index(text, `"minimum-stability"`))
		out = append(out, md009.Finding(scan.Low, "composer.json", line, `minimum-stability is "dev". Use "stable" and allow single exceptions with an @ flag.`))
	}
	return out
}

func checkAudit(p *scan.Project) []scan.Finding {
	if !p.Exists("composer.json") {
		return nil
	}
	ci := p.Find(3, func(b string) bool {
		return strings.HasSuffix(b, ".yml") || strings.HasSuffix(b, ".yaml")
	})
	var found, anyCI bool
	for _, rel := range ci {
		if !strings.HasPrefix(rel, ".github/workflows/") && rel != ".gitlab-ci.yml" && rel != "bitbucket-pipelines.yml" && rel != ".circleci/config.yml" {
			continue
		}
		anyCI = true
		data, _ := p.Read(rel)
		if strings.Contains(string(data), "composer audit") {
			found = true
		}
	}
	if found {
		return nil
	}
	if !anyCI {
		return []scan.Finding{md010.Finding(scan.Low, "composer.json", 0, "No CI configuration found, so nothing runs composer audit.")}
	}
	return []scan.Finding{md010.Finding(scan.Low, "composer.json", 0, "No CI file runs composer audit. Add a step so known vulnerable packages fail the build.")}
}
