package cast

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompileAllFiveTargetsAndZeroDrift(t *testing.T) {
	dir := t.TempDir()
	clean := DemoCleanManifest()
	files, err := CompileAll(clean, dir, AllTargets)
	if err != nil {
		t.Fatalf("CompileAll: %v", err)
	}
	if len(files) != 5 {
		t.Fatalf("expected 5 target files, got %d", len(files))
	}

	// Verify VS Code uses "servers", "type", and "${env:...}"
	vsBytes, err := os.ReadFile(filepath.Join(dir, ".vscode", "mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	vsStr := string(vsBytes)
	for _, want := range []string{`"servers"`, `"type": "stdio"`, `"type": "http"`, `"${env:GITHUB_TOKEN}"`} {
		if !strings.Contains(vsStr, want) {
			t.Errorf("vscode config missing %s:\n%s", want, vsStr)
		}
	}

	// Verify Windsurf uses serverUrl for remote endpoints
	wsBytes, err := os.ReadFile(filepath.Join(dir, ".windsurf", "mcp_config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(wsBytes), `"serverUrl"`) {
		t.Errorf("windsurf config missing serverUrl:\n%s", string(wsBytes))
	}

	// Verify Codex TOML format
	cxBytes, err := os.ReadFile(filepath.Join(dir, ".codex", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}
	cxStr := string(cxBytes)
	for _, want := range []string{"[mcp_servers.github]", "[mcp_servers.github.env]", "GITHUB_PERSONAL_ACCESS_TOKEN = \"${GITHUB_TOKEN}\""} {
		if !strings.Contains(cxStr, want) {
			t.Errorf("codex config missing %s:\n%s", want, cxStr)
		}
	}

	// Audit against freshly compiled directory must be 100/100 Grade A
	rep, err := Audit("mcpcast.json", clean, dir, AllTargets)
	if err != nil {
		t.Fatalf("Audit clean: %v", err)
	}
	if len(rep.Findings) != 0 || rep.HealthScore != 100 || rep.Grade != "A" {
		t.Fatalf("expected 100/100 Grade A, got score=%d findings=%+v", rep.HealthScore, rep.Findings)
	}

	// Introduce manual drift in .cursor/mcp.json -> must catch MC002
	_ = os.WriteFile(filepath.Join(dir, ".cursor", "mcp.json"), []byte(`{"mcpServers":{}}`), 0o644)
	driftRep, err := Audit("mcpcast.json", clean, dir, AllTargets)
	if err != nil {
		t.Fatal(err)
	}
	foundDrift := false
	for _, f := range driftRep.Findings {
		if f.RuleID == "MC002" && f.Server == "cursor" {
			foundDrift = true
		}
	}
	if !foundDrift {
		t.Errorf("expected MC002 drift on cursor, got %+v", driftRep.Findings)
	}
}

func TestAuditBrokenManifestTriggersRules(t *testing.T) {
	broken := DemoBrokenManifest()
	broken.Servers["empty-srv"] = ServerSpec{} // trigger MC006
	rep, err := Audit("broken.json", broken, t.TempDir(), []string{"claude"})
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]int)
	for _, f := range rep.Findings {
		got[f.RuleID]++
	}
	for _, want := range []string{"MC001", "MC002", "MC003", "MC004", "MC005", "MC006", "MC007"} {
		if got[want] == 0 {
			t.Errorf("expected rule %s to fire, findings=%+v", want, rep.Findings)
		}
	}
	if rep.Grade != "F" {
		t.Errorf("expected Grade F, got %s (%d)", rep.Grade, rep.HealthScore)
	}
	if !strings.Contains(FormatTable(rep), "MC001") || !strings.Contains(FormatMarkdown(rep), "HARDCODED_SECRET") {
		t.Errorf("unexpected rendered output")
	}
	js, err := FormatJSON(rep)
	if err != nil || !strings.Contains(string(js), `"MC003"`) {
		t.Errorf("FormatJSON unexpected: err=%v", err)
	}
}

func TestLoadManifestBothKeysAndErrors(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "mcp.json")
	b, _ := json.Marshal(map[string]any{"mcpServers": DemoCleanManifest().Servers})
	_ = os.WriteFile(p, b, 0o644)

	m, err := LoadManifest(p)
	if err != nil || len(m.Servers) != 3 {
		t.Fatalf("LoadManifest failed: err=%v m=%+v", err, m)
	}
	if _, err := LoadManifest("/nonexistent/mcp.json"); err == nil {
		t.Error("expected missing file error")
	}
	if _, err := TargetRelPath("unknown-ide"); err == nil {
		t.Error("expected unsupported target error")
	}
}
