package rules

import (
	"strings"
)

// envEntry is one KEY=VALUE line from an env file.
type envEntry struct {
	Key   string
	Value string
	Line  int
}

// parseEnv reads KEY=VALUE lines. It ignores comments and blank lines, strips
// a leading "export ", and removes matching quotes and trailing inline comments
// from unquoted values.
func parseEnv(text string) []envEntry {
	var out []envEntry
	for i, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		eq := strings.Index(line, "=")
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		if len(val) >= 2 && (val[0] == '"' || val[0] == '\'') {
			if end := strings.IndexByte(val[1:], val[0]); end >= 0 {
				val = val[1 : 1+end]
			}
		} else if hash := strings.Index(val, " #"); hash >= 0 {
			val = strings.TrimSpace(val[:hash])
		}
		out = append(out, envEntry{Key: key, Value: val, Line: i + 1})
	}
	return out
}

// isProductionEnvFile reports whether a file name looks like an env file for
// production, such as .env.production, .env.prod or .env.live.
func isProductionEnvFile(base string) bool {
	switch base {
	case ".env.production", ".env.prod", ".env.live":
		return true
	}
	return strings.HasPrefix(base, ".env.production.") || strings.HasPrefix(base, ".env.prod.")
}

func isEnvFile(base string) bool {
	return base == ".env" || strings.HasPrefix(base, ".env.")
}

func isTruthy(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1", "yes", "on":
		return true
	}
	return false
}

// isInterpolated reports whether a value is a variable reference such as
// ${DB_PASSWORD} or $DB_PASSWORD, which means the real value lives elsewhere.
func isInterpolated(v string) bool {
	return strings.Contains(v, "${") || strings.HasPrefix(v, "$")
}
