package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/zhaizhoux/mcpcast/internal/cast"
)

const version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 2
	}
	switch args[0] {
	case "compile":
		return runCompile(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "demo":
		return runDemo(stdout, stderr)
	case "version", "--version", "-v":
		fmt.Fprintf(stdout, "mcpcast v%s\n", version)
		return 0
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "mcpcast: unknown subcommand %q\n\n", args[0])
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `mcpcast — Cross-IDE MCP server config compiler & security/drift auditor

Usage:
  mcpcast compile [mcpcast.json] [--out-dir .] [--targets claude,cursor,vscode,windsurf,codex]
  mcpcast check   [mcpcast.json] [--out-dir .] [--targets claude,cursor,vscode,windsurf,codex] [--format table|json|markdown] [--fail-on high|medium|low|none]
  mcpcast demo
  mcpcast version
`)
}

func splitFlagsAndPositional(args []string, valueFlags map[string]bool) ([]string, []string) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && valueFlags[a] && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	return flags, pos
}

func parseTargets(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, ",") {
		t := strings.TrimSpace(p)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func runCompile(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("compile", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outDir := fs.String("out-dir", ".", "workspace directory to write generated IDE MCP configs")
	targetsFlag := fs.String("targets", strings.Join(cast.AllTargets, ","), "comma-separated IDE targets")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--out-dir": true, "-out-dir": true,
		"--targets": true, "-targets": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	src := "mcpcast.json"
	if len(posArgs) > 0 {
		src = posArgs[0]
	}

	m, err := cast.LoadManifest(src)
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast compile: %v\n", err)
		return 2
	}
	files, err := cast.CompileAll(m, *outDir, parseTargets(*targetsFlag))
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast compile: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "Compiled %d MCP server(s) from %s -> %d IDE target(s):\n", len(m.Servers), src, len(files))
	for _, f := range files {
		fmt.Fprintf(stdout, "  - %-8s -> %s (%d bytes)\n", f.Target, f.RelPath, len(f.Content))
	}
	return 0
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outDir := fs.String("out-dir", "", "optional workspace directory to verify generated target drift")
	targetsFlag := fs.String("targets", "", "comma-separated IDE targets to check for drift")
	format := fs.String("format", "table", "output format: table, json, or markdown")
	failOn := fs.String("fail-on", "high", "exit non-zero threshold: high, medium, low, or none")

	flagArgs, posArgs := splitFlagsAndPositional(args, map[string]bool{
		"--out-dir": true, "-out-dir": true,
		"--targets": true, "-targets": true,
		"--format": true, "-format": true,
		"--fail-on": true, "-fail-on": true,
	})
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	src := "mcpcast.json"
	if len(posArgs) > 0 {
		src = posArgs[0]
	}

	m, err := cast.LoadManifest(src)
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast check: %v\n", err)
		return 2
	}
	targets := parseTargets(*targetsFlag)
	if *outDir != "" && len(targets) == 0 {
		targets = cast.AllTargets
	}
	rep, err := cast.Audit(src, m, *outDir, targets)
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast check: %v\n", err)
		return 2
	}

	switch strings.ToLower(*format) {
	case "table":
		fmt.Fprint(stdout, cast.FormatTable(rep))
	case "markdown", "md":
		fmt.Fprint(stdout, cast.FormatMarkdown(rep))
	case "json":
		b, err := cast.FormatJSON(rep)
		if err != nil {
			fmt.Fprintf(stderr, "mcpcast check: marshal json: %v\n", err)
			return 2
		}
		fmt.Fprintln(stdout, string(b))
	default:
		fmt.Fprintf(stderr, "mcpcast check: unsupported format %q\n", *format)
		return 2
	}

	switch strings.ToLower(*failOn) {
	case "none":
		return 0
	case "high":
		if rep.HighCount > 0 {
			return 1
		}
	case "medium":
		if rep.HighCount > 0 || rep.MediumCount > 0 {
			return 1
		}
	case "low":
		if len(rep.Findings) > 0 {
			return 1
		}
	default:
		fmt.Fprintf(stderr, "mcpcast check: unsupported --fail-on %q\n", *failOn)
		return 2
	}
	return 0
}

func runDemo(stdout, stderr io.Writer) int {
	tmp, err := os.MkdirTemp("", "mcpcast-demo-*")
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast demo: %v\n", err)
		return 2
	}
	defer os.RemoveAll(tmp)

	fmt.Fprintln(stdout, "=== 1) Auditing Vulnerable MCP Config (`mcpcast check`) ===")
	repBad, err := cast.Audit("demo/mcpcast.broken.json", cast.DemoBrokenManifest(), "", nil)
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast demo: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, cast.FormatTable(repBad))

	fmt.Fprintln(stdout, "=== 2) Compiling Hardened Manifest to All 5 IDEs (`mcpcast compile`) ===")
	clean := cast.DemoCleanManifest()
	files, err := cast.CompileAll(clean, tmp, cast.AllTargets)
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast demo: %v\n", err)
		return 2
	}
	for _, f := range files {
		fmt.Fprintf(stdout, "  - %-8s -> %-26s (%d bytes)\n", f.Target, f.RelPath, len(f.Content))
	}
	fmt.Fprintln(stdout)

	// Show generated Codex TOML snippet
	for _, f := range files {
		if f.Target == "codex" {
			fmt.Fprintln(stdout, "--- Generated .codex/config.toml ---")
			fmt.Fprintln(stdout, strings.TrimSpace(string(f.Content)))
			fmt.Fprintln(stdout)
		}
	}

	fmt.Fprintln(stdout, "=== 3) Verifying Zero Drift Across All 5 IDE Targets (`mcpcast check`) ===")
	repGood, err := cast.Audit("demo/mcpcast.json", clean, tmp, cast.AllTargets)
	if err != nil {
		fmt.Fprintf(stderr, "mcpcast demo: %v\n", err)
		return 2
	}
	fmt.Fprint(stdout, cast.FormatTable(repGood))
	return 0
}
