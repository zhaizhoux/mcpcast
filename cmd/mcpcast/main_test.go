package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhaizhoux/mcpcast/internal/cast"
)

func TestCLIDemoVersionHelp(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := run([]string{"version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "mcpcast v") {
		t.Fatalf("version failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"--help"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "mcpcast compile") {
		t.Fatalf("help failed: code=%d", code)
	}
	out.Reset()
	if code := run([]string{"demo"}, &out, &errBuf); code != 0 {
		t.Fatalf("demo failed: code=%d err=%q", code, errBuf.String())
	}
	for _, want := range []string{"MC001", "MC003", "[mcp_servers.github]", "100/100 (Grade A)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("demo missing %q:\n%s", want, out.String())
		}
	}
}

func TestCLICompileAndCheckFlow(t *testing.T) {
	dir := t.TempDir()
	cleanPath := filepath.Join(dir, "mcpcast.json")
	badPath := filepath.Join(dir, "bad.json")
	bGood, _ := json.MarshalIndent(cast.DemoCleanManifest(), "", "  ")
	bBad, _ := json.MarshalIndent(cast.DemoBrokenManifest(), "", "  ")
	_ = os.WriteFile(cleanPath, bGood, 0o644)
	_ = os.WriteFile(badPath, bBad, 0o644)

	var out, errBuf bytes.Buffer
	if code := run([]string{"compile", cleanPath, "--out-dir", dir}, &out, &errBuf); code != 0 {
		t.Fatalf("compile failed: code=%d err=%q", code, errBuf.String())
	}
	out.Reset()
	if code := run([]string{"check", cleanPath, "--out-dir", dir, "--format", "json", "--fail-on", "low"}, &out, &errBuf); code != 0 {
		t.Fatalf("check clean failed: code=%d out=%s err=%q", code, out.String(), errBuf.String())
	}
	if !strings.Contains(out.String(), `"health_score": 100`) {
		t.Errorf("expected score 100 json:\n%s", out.String())
	}

	out.Reset()
	if code := run([]string{"check", badPath, "--format", "markdown", "--fail-on", "high"}, &out, &errBuf); code != 1 {
		t.Fatalf("expected exit 1 on broken manifest, got %d", code)
	}
	if code := run(nil, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on no args, got %d", code)
	}
	if code := run([]string{"unknown"}, &out, &errBuf); code != 2 {
		t.Fatalf("expected exit 2 on unknown cmd, got %d", code)
	}
}
