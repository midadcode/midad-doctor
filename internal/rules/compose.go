package rules

import (
	"strings"

	"github.com/midadcode/midad-doctor/internal/scan"
	"gopkg.in/yaml.v3"
)

// composeService is the part of a Compose service the rules care about.
type composeService struct {
	Name    string
	Line    int
	Image   string
	Ports   []string
	Command string
	Env     map[string]string
}

func composeFiles(p *scan.Project) []string {
	return p.Find(3, func(base string) bool {
		if !strings.HasSuffix(base, ".yml") && !strings.HasSuffix(base, ".yaml") {
			return false
		}
		return strings.HasPrefix(base, "docker-compose") || strings.HasPrefix(base, "compose.") || strings.HasPrefix(base, "compose-")
	})
}

// loadCompose parses a Compose file. It returns nil if the file is not valid
// YAML or has no services.
func loadCompose(p *scan.Project, rel string) []composeService {
	data, ok := p.Read(rel)
	if !ok {
		return nil
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil || len(doc.Content) == 0 {
		return nil
	}
	root := doc.Content[0]
	services := mapValue(root, "services")
	if services == nil || services.Kind != yaml.MappingNode {
		return nil
	}
	var out []composeService
	for i := 0; i+1 < len(services.Content); i += 2 {
		key, val := services.Content[i], services.Content[i+1]
		svc := composeService{Name: key.Value, Line: key.Line, Env: map[string]string{}}
		if n := mapValue(val, "image"); n != nil {
			svc.Image = n.Value
		}
		if n := mapValue(val, "command"); n != nil {
			svc.Command = nodeText(n)
		}
		if n := mapValue(val, "ports"); n != nil && n.Kind == yaml.SequenceNode {
			for _, item := range n.Content {
				svc.Ports = append(svc.Ports, portText(item))
			}
		}
		if n := mapValue(val, "environment"); n != nil {
			readEnvironment(n, svc.Env)
		}
		out = append(out, svc)
	}
	return out
}

func mapValue(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func nodeText(n *yaml.Node) string {
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	var parts []string
	for _, c := range n.Content {
		parts = append(parts, c.Value)
	}
	return strings.Join(parts, " ")
}

// portText turns a short ("8080:80") or long (published/target/host_ip) port
// entry into the short form "host_ip:published:target".
func portText(n *yaml.Node) string {
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	pub, tgt, ip := "", "", ""
	if v := mapValue(n, "published"); v != nil {
		pub = v.Value
	}
	if v := mapValue(n, "target"); v != nil {
		tgt = v.Value
	}
	if v := mapValue(n, "host_ip"); v != nil {
		ip = v.Value
	}
	if pub == "" {
		return tgt
	}
	if ip != "" {
		return ip + ":" + pub + ":" + tgt
	}
	return pub + ":" + tgt
}

func readEnvironment(n *yaml.Node, into map[string]string) {
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			into[n.Content[i].Value] = n.Content[i+1].Value
		}
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if eq := strings.Index(item.Value, "="); eq > 0 {
				into[item.Value[:eq]] = item.Value[eq+1:]
			}
		}
	}
}

// portExposed reports whether a short-form port mapping publishes the port on
// every network interface. "80" only exposes the port to other containers, and
// "127.0.0.1:8080:80" only to the host itself.
func portExposed(port string) bool {
	port = strings.TrimSpace(strings.Trim(port, `"'`))
	if i := strings.Index(port, "/"); i >= 0 {
		port = port[:i]
	}
	if strings.HasPrefix(port, "[") {
		end := strings.Index(port, "]")
		if end < 0 {
			return true
		}
		return port[1:end] != "::1"
	}
	parts := strings.Split(port, ":")
	switch len(parts) {
	case 1:
		return false
	case 2:
		return true
	default:
		ip := parts[0]
		return ip != "127.0.0.1" && ip != "localhost"
	}
}

// imageIs reports whether the image's repository name (without registry,
// namespace or tag) equals name or has it as a prefix, for example
// "bitnami/redis:7" is a redis image.
func imageIs(image, name string) bool {
	image = strings.ToLower(image)
	if i := strings.Index(image, "@"); i >= 0 {
		image = image[:i]
	}
	if i := strings.LastIndex(image, ":"); i >= 0 && !strings.Contains(image[i:], "/") {
		image = image[:i]
	}
	if i := strings.LastIndex(image, "/"); i >= 0 {
		image = image[i+1:]
	}
	return image == name || strings.HasPrefix(image, name+"-")
}
