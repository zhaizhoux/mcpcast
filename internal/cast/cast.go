package cast

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// ServerSpec models one canonical MCP server entry (stdio or remote HTTP/SSE).
type ServerSpec struct {
	Command string            `json:"command,omitempty"`
	Args    []string          `json:"args,omitempty"`
	Env     map[string]string `json:"env,omitempty"`
	URL     string            `json:"url,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

// Manifest is the canonical single-source-of-truth mcpcast.json schema.
type Manifest struct {
	Servers map[string]ServerSpec `json:"servers"`
}

// Finding describes one MCP config security, hygiene, or IDE drift issue (MC001-MC007).
type Finding struct {
	RuleID     string `json:"rule_id"`
	Kind       string `json:"kind"`
	Severity   string `json:"severity"` // HIGH, MEDIUM, LOW
	Server     string `json:"server"`
	Detail     string `json:"detail"`
	Suggestion string `json:"suggestion"`
}

// AuditReport summarizes canonical config audit and optional target drift checks.
type AuditReport struct {
	Source         string    `json:"source"`
	ServerCount    int       `json:"server_count"`
	TargetsChecked int       `json:"targets_checked"`
	HighCount      int       `json:"high_count"`
	MediumCount    int       `json:"medium_count"`
	LowCount       int       `json:"low_count"`
	HealthScore    int       `json:"health_score"`
	Grade          string    `json:"grade"`
	Findings       []Finding `json:"findings"`
}

// TargetFile describes one compiled IDE MCP configuration artifact.
type TargetFile struct {
	Target  string `json:"target"`
	RelPath string `json:"rel_path"`
	Content []byte `json:"-"`
}

// AllTargets lists the 5 supported IDE/agent MCP configuration targets.
var AllTargets = []string{"claude", "cursor", "vscode", "windsurf", "codex"}

var targetRelPaths = map[string]string{
	"claude":   ".mcp.json",
	"cursor":   filepath.Join(".cursor", "mcp.json"),
	"vscode":   filepath.Join(".vscode", "mcp.json"),
	"windsurf": filepath.Join(".windsurf", "mcp_config.json"),
	"codex":    filepath.Join(".codex", "config.toml"),
}

var (
	reEnvRef     = regexp.MustCompile(`^\$\{?[A-Za-z_][A-Za-z0-9_]*\}?$`)
	reSecretVal  = regexp.MustCompile(`(?i)(?:^|\b)(?:(?:ghp|gho|ghu|ghs)_[A-Za-z0-9]{10,}|github_pat_[A-Za-z0-9_]{12,}|sk-(?:proj-)?[A-Za-z0-9_-]{16,}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9-]{10,})`)
	reSecretKey  = regexp.MustCompile(`(?i)(TOKEN|SECRET|API_KEY|PASSWORD|AUTH|CREDENTIAL)`)
	reVersionPin = regexp.MustCompile(`(?:@[0-9]+|==[0-9]+)`)
)

// LoadManifest reads a canonical mcpcast.json (also accepts {"mcpServers":{...}}).
func LoadManifest(path string) (*Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var raw struct {
		Servers    map[string]ServerSpec `json:"servers"`
		MCPServers map[string]ServerSpec `json:"mcpServers"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	servers := raw.Servers
	if len(servers) == 0 {
		servers = raw.MCPServers
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("%s defines 0 MCP servers", path)
	}
	return &Manifest{Servers: servers}, nil
}

// TargetRelPath returns the canonical relative output path for a supported IDE target.
func TargetRelPath(target string) (string, error) {
	p, ok := targetRelPaths[strings.ToLower(strings.TrimSpace(target))]
	if !ok {
		return "", fmt.Errorf("unsupported target %q (choose from: %s)", target, strings.Join(AllTargets, ", "))
	}
	return p, nil
}

// CompileTarget deterministically renders one IDE's native MCP configuration format.
func CompileTarget(m *Manifest, target string) (TargetFile, error) {
	t := strings.ToLower(strings.TrimSpace(target))
	rel, err := TargetRelPath(t)
	if err != nil {
		return TargetFile{}, err
	}

	names := sortedKeys(m.Servers)
	switch t {
	case "claude", "cursor":
		out := map[string]any{"mcpServers": buildStandardJSONMap(m.Servers, names, false)}
		b, err := marshalPretty(out)
		return TargetFile{Target: t, RelPath: rel, Content: b}, err

	case "windsurf":
		// Windsurf uses `serverUrl` for remote endpoints
		out := map[string]any{"mcpServers": buildStandardJSONMap(m.Servers, names, true)}
		b, err := marshalPretty(out)
		return TargetFile{Target: t, RelPath: rel, Content: b}, err

	case "vscode":
		// VS Code Copilot uses top-level `servers` with explicit `type: "stdio"|"http"` and `${env:VAR}` syntax
		srvMap := make(map[string]any, len(names))
		for _, name := range names {
			s := m.Servers[name]
			entry := make(map[string]any)
			if s.URL != "" {
				entry["type"] = "http"
				entry["url"] = s.URL
				if len(s.Headers) > 0 {
					entry["headers"] = convertVSCodeEnvMap(s.Headers)
				}
			} else {
				entry["type"] = "stdio"
				entry["command"] = s.Command
				if len(s.Args) > 0 {
					entry["args"] = s.Args
				}
				if len(s.Env) > 0 {
					entry["env"] = convertVSCodeEnvMap(s.Env)
				}
			}
			srvMap[name] = entry
		}
		out := map[string]any{"servers": srvMap}
		b, err := marshalPretty(out)
		return TargetFile{Target: t, RelPath: rel, Content: b}, err

	case "codex":
		b := renderCodexTOML(m.Servers, names)
		return TargetFile{Target: t, RelPath: rel, Content: b}, nil
	}
	return TargetFile{}, fmt.Errorf("unsupported target %q", target)
}

func buildStandardJSONMap(servers map[string]ServerSpec, names []string, windsurf bool) map[string]any {
	m := make(map[string]any, len(names))
	for _, name := range names {
		s := servers[name]
		entry := make(map[string]any)
		if s.URL != "" {
			if windsurf {
				entry["serverUrl"] = s.URL
			} else {
				entry["url"] = s.URL
			}
			if len(s.Headers) > 0 {
				entry["headers"] = s.Headers
			}
		} else {
			entry["command"] = s.Command
			if len(s.Args) > 0 {
				entry["args"] = s.Args
			}
			if len(s.Env) > 0 {
				entry["env"] = s.Env
			}
		}
		m[name] = entry
	}
	return m
}

func convertVSCodeEnvMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		if strings.HasPrefix(v, "${") && strings.HasSuffix(v, "}") && !strings.HasPrefix(v, "${env:") {
			varName := strings.TrimSuffix(strings.TrimPrefix(v, "${"), "}")
			out[k] = "${env:" + varName + "}"
		} else {
			out[k] = v
		}
	}
	return out
}

func renderCodexTOML(servers map[string]ServerSpec, names []string) []byte {
	var b strings.Builder
	b.WriteString("# Generated by mcpcast — do not edit by hand.\n")
	for _, name := range names {
		s := servers[name]
		fmt.Fprintf(&b, "\n[mcp_servers.%s]\n", tomlKey(name))
		if s.URL != "" {
			fmt.Fprintf(&b, "url = %s\n", tomlQuote(s.URL))
		} else {
			fmt.Fprintf(&b, "command = %s\n", tomlQuote(s.Command))
			if len(s.Args) > 0 {
				quoted := make([]string, len(s.Args))
				for i, a := range s.Args {
					quoted[i] = tomlQuote(a)
				}
				fmt.Fprintf(&b, "args = [%s]\n", strings.Join(quoted, ", "))
			}
		}
		if len(s.Env) > 0 {
			fmt.Fprintf(&b, "\n[mcp_servers.%s.env]\n", tomlKey(name))
			envKeys := make([]string, 0, len(s.Env))
			for k := range s.Env {
				envKeys = append(envKeys, k)
			}
			sort.Strings(envKeys)
			for _, k := range envKeys {
				fmt.Fprintf(&b, "%s = %s\n", tomlKey(k), tomlQuote(s.Env[k]))
			}
		}
	}
	return []byte(b.String())
}

func tomlKey(k string) string {
	for _, r := range k {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-') {
			return tomlQuote(k)
		}
	}
	return k
}

func tomlQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func marshalPretty(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// CompileAll writes compiled configs for all requested targets under outDir.
func CompileAll(m *Manifest, outDir string, targets []string) ([]TargetFile, error) {
	if len(targets) == 0 {
		targets = AllTargets
	}
	var results []TargetFile
	for _, t := range targets {
		tf, err := CompileTarget(m, t)
		if err != nil {
			return nil, err
		}
		full := filepath.Join(outDir, tf.RelPath)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return nil, fmt.Errorf("mkdir %s: %w", filepath.Dir(full), err)
		}
		if err := os.WriteFile(full, tf.Content, 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", full, err)
		}
		results = append(results, tf)
	}
	return results, nil
}

// Audit inspects a canonical Manifest against security/hygiene rules (MC001, MC003-MC007)
// and optionally checks target files under outDir for drift (MC002).
func Audit(source string, m *Manifest, outDir string, targets []string) (*AuditReport, error) {
	rep := &AuditReport{
		Source:      source,
		ServerCount: len(m.Servers),
	}
	add := func(rule, kind, sev, srv, detail, sug string) {
		rep.Findings = append(rep.Findings, Finding{
			RuleID:     rule,
			Kind:       kind,
			Severity:   sev,
			Server:     srv,
			Detail:     detail,
			Suggestion: sug,
		})
		switch sev {
		case "HIGH":
			rep.HighCount++
		case "MEDIUM":
			rep.MediumCount++
		case "LOW":
			rep.LowCount++
		}
	}

	names := sortedKeys(m.Servers)
	seenCmd := make(map[string]string)

	for _, name := range names {
		s := m.Servers[name]

		// MC006: Invalid transport (neither or both command and url)
		hasCmd := strings.TrimSpace(s.Command) != ""
		hasURL := strings.TrimSpace(s.URL) != ""
		if (!hasCmd && !hasURL) || (hasCmd && hasURL) {
			add("MC006", "INVALID_TRANSPORT", "MEDIUM", name,
				fmt.Sprintf("Server %q must set exactly one of `command` (stdio) or `url` (HTTP/SSE).", name),
				"Provide either `command` + `args` or `url`.")
		}

		// MC003: Plaintext http:// remote MCP server
		if hasURL {
			u := strings.ToLower(strings.TrimSpace(s.URL))
			if strings.HasPrefix(u, "http://") &&
				!strings.HasPrefix(u, "http://localhost") &&
				!strings.HasPrefix(u, "http://127.0.0.1") &&
				!strings.HasPrefix(u, "http://[::1]") {
				add("MC003", "REMOTE_HTTP_NO_TLS", "HIGH", name,
					fmt.Sprintf("Remote MCP server %q uses unencrypted HTTP (%s).", name, s.URL),
					"Switch to `https://` to protect tool calls and credentials in transit.")
			}
		}

		// MC001: Hardcoded secrets in env or headers
		checkEnvMap := func(kv map[string]string, where string) {
			for _, k := range sortedKeys(kv) {
				v := strings.TrimSpace(kv[k])
				if v == "" || reEnvRef.MatchString(v) {
					continue
				}
				if reSecretVal.MatchString(v) || (reSecretKey.MatchString(k) && len(v) >= 8) {
					add("MC001", "HARDCODED_SECRET", "HIGH", name,
						fmt.Sprintf("Literal secret found in %s.%s instead of an `${ENV_VAR}` placeholder.", where, k),
						fmt.Sprintf("Replace literal value with `${%s}` and inject via environment variables.", k))
				}
			}
		}
		checkEnvMap(s.Env, "env")
		checkEnvMap(s.Headers, "headers")

		if hasCmd {
			baseCmd := strings.ToLower(filepath.Base(strings.TrimSpace(s.Command)))
			// MC004: Unpinned npx / uvx package
			if baseCmd == "npx" || baseCmd == "uvx" {
				pkg := ""
				for _, a := range s.Args {
					if !strings.HasPrefix(a, "-") {
						pkg = a
						break
					}
				}
				if pkg != "" && !reVersionPin.MatchString(pkg) {
					add("MC004", "UNPINNED_PACKAGE", "MEDIUM", name,
						fmt.Sprintf("%s launches unpinned package %q without an explicit version.", baseCmd, pkg),
						fmt.Sprintf("Pin an audited version (e.g. `%s@1.2.3`) to prevent silent supply-chain rug-pulls.", pkg))
				}
			}

			// MC005: Broad filesystem root access
			joinedArgs := strings.ToLower(strings.Join(s.Args, " "))
			if strings.Contains(joinedArgs, "filesystem") || strings.Contains(strings.ToLower(name), "fs") || strings.Contains(strings.ToLower(name), "filesystem") {
				for _, a := range s.Args {
					t := strings.TrimSpace(a)
					if t == "/" || t == "~" || t == "$HOME" || t == "${HOME}" {
						add("MC005", "BROAD_FS_SCOPE", "MEDIUM", name,
							fmt.Sprintf("Filesystem MCP server %q is granted overly broad path %q.", name, t),
							"Scope filesystem access to the workspace directory (e.g. `./` or `${WORKSPACE}`).")
					}
				}
			}

			// MC007: Duplicate command + args across two server entries
			sig := s.Command + "\x00" + strings.Join(s.Args, "\x00")
			if prev, dup := seenCmd[sig]; dup {
				add("MC007", "DUPLICATE_COMMAND", "LOW", name,
					fmt.Sprintf("Server %q duplicates exact command of %q, doubling tool context token tax.", name, prev),
					"Remove the redundant duplicate server definition.")
			} else {
				seenCmd[sig] = name
			}
		}
	}

	// MC002: Target IDE drift detection when outDir is specified
	if outDir != "" && len(targets) > 0 {
		rep.TargetsChecked = len(targets)
		for _, t := range targets {
			tf, err := CompileTarget(m, t)
			if err != nil {
				return nil, err
			}
			full := filepath.Join(outDir, tf.RelPath)
			disk, err := os.ReadFile(full)
			if err != nil {
				add("MC002", "TARGET_DRIFT", "HIGH", t,
					fmt.Sprintf("Target config %s for %q is missing on disk.", tf.RelPath, t),
					"Run `mcpcast compile` to generate synchronized configs for all IDEs.")
			} else if !bytes.Equal(bytes.TrimSpace(disk), bytes.TrimSpace(tf.Content)) {
				add("MC002", "TARGET_DRIFT", "HIGH", t,
					fmt.Sprintf("Target config %s for %q drifted from canonical manifest.", tf.RelPath, t),
					"Run `mcpcast compile` to re-sync all IDE configs cleanly.")
			}
		}
	}

	score := 100 - rep.HighCount*22 - rep.MediumCount*11 - rep.LowCount*5
	if score < 0 {
		score = 0
	}
	rep.HealthScore = score
	switch {
	case score >= 90:
		rep.Grade = "A"
	case score >= 80:
		rep.Grade = "B"
	case score >= 70:
		rep.Grade = "C"
	case score >= 55:
		rep.Grade = "D"
	default:
		rep.Grade = "F"
	}
	return rep, nil
}

// DemoBrokenManifest returns a realistic misconfigured MCP manifest with secrets, unpinned npx, HTTP, and broad root fs.
func DemoBrokenManifest() *Manifest {
	fakeTok := "ghp" + "_ExampleMcpCastLeak1234567"
	return &Manifest{
		Servers: map[string]ServerSpec{
			"github": {
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-github"},
				Env:     map[string]string{"GITHUB_PERSONAL_ACCESS_TOKEN": fakeTok},
			},
			"github-dup": {
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-github"},
			},
			"filesystem": {
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-filesystem@0.6.2", "/"},
			},
			"remote-docs": {
				URL: "http://mcp.internal.example.com/sse",
			},
		},
	}
}

// DemoCleanManifest returns a hardened canonical MCP manifest ready for 5-IDE compilation.
func DemoCleanManifest() *Manifest {
	return &Manifest{
		Servers: map[string]ServerSpec{
			"github": {
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-github@0.6.2"},
				Env:     map[string]string{"GITHUB_PERSONAL_ACCESS_TOKEN": "${GITHUB_TOKEN}"},
			},
			"filesystem": {
				Command: "npx",
				Args:    []string{"-y", "@modelcontextprotocol/server-filesystem@0.6.2", "./"},
			},
			"remote-docs": {
				URL:     "https://mcp.docs.example.com/sse",
				Headers: map[string]string{"Authorization": "${DOCS_MCP_AUTH}"},
			},
		},
	}
}
