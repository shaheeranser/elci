package kensaku

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// T3/R6: the CLI trace path is the only Kensaku surface that exposes which
// aliases it expanded (probed 2026-12-13: GET /search and the MCP tool omit
// the interpretation trace). The tracer drives kensaku-cli search --json.
func TestCLITracerParsesInterpretation(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "kensaku-cli")
	output := `{"results":[],"total":2,"interpretation":[` +
		`{"kind":"alias","label":"Alias: mintgrove","raw":"re:\"(?i)(mintgrove|caramelquartz)\"","source":"mintgrove"}` +
		`]}`
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s' '"+output+"'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	tracer := NewCLITracer(script, filepath.Join(dir, "data"))
	traces, err := tracer.TraceAliases(context.Background(), "mintgrove")
	if err != nil {
		t.Fatal(err)
	}
	if len(traces) != 1 || traces[0].Kind != "alias" || traces[0].Source != "mintgrove" ||
		traces[0].Label != "Alias: mintgrove" {
		t.Fatalf("traces = %+v", traces)
	}
}

func TestCLITracerReturnsNoTracesWithoutAliasMatches(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "kensaku-cli")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s' '{\"results\":[],\"interpretation\":[]}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	tracer := NewCLITracer(script, "")
	traces, err := tracer.TraceAliases(context.Background(), "bluetern")
	if err != nil {
		t.Fatal(err)
	}
	if len(traces) != 0 {
		t.Fatalf("traces = %+v", traces)
	}
}

func TestCLITracerFailsOnToolError(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "kensaku-cli")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf 'no Kensaku index found\\n' >&2\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	tracer := NewCLITracer(script, "")
	if _, err := tracer.TraceAliases(context.Background(), "mintgrove"); err == nil {
		t.Fatal("tool error accepted by the tracer")
	}
}

func TestCLITracerPassesDataDir(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "kensaku-cli")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s' \"$KENSAKU_DATA_DIR\" > \""+dir+"/seen\"\nprintf '{\"interpretation\":[]}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dataDir := filepath.Join(dir, "data")
	tracer := NewCLITracer(script, dataDir)
	if _, err := tracer.TraceAliases(context.Background(), "mintgrove"); err != nil {
		t.Fatal(err)
	}
	seen, err := os.ReadFile(filepath.Join(dir, "seen"))
	if err != nil {
		t.Fatal(err)
	}
	if string(seen) != dataDir {
		t.Fatalf("data dir passed to the tool: %q", seen)
	}
}
