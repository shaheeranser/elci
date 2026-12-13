package kensaku

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// The CLI is the only trace-bearing surface in Kensaku 1.0.20: GET /search
// and the MCP search tool return expanded hits without the interpretation
// trace (probed live 2026-12-13). The tracer shells out to kensaku-cli, whose
// search --json output carries interpretation entries naming the alias terms
// the engine itself expanded.

// AliasTrace is one engine-side alias attribution from the CLI trace.
type AliasTrace struct {
	Kind   string `json:"kind"`
	Label  string `json:"label"`
	Raw    string `json:"raw,omitempty"`
	Source string `json:"source,omitempty"`
}

// CLITracer reads Kensaku's alias trace through its CLI JSON output.
type CLITracer struct {
	binary  string
	dataDir string
}

// NewCLITracer wires a tracer. An empty dataDir inherits the user's default
// Kensaku data directory; an isolated dir keeps the trace off private data.
func NewCLITracer(binary, dataDir string) *CLITracer {
	return &CLITracer{binary: binary, dataDir: dataDir}
}

// TraceAliases returns the engine's interpretation trace for a query.
func (tracer *CLITracer) TraceAliases(ctx context.Context, query string) ([]AliasTrace, error) {
	command := exec.CommandContext(ctx, tracer.binary, "search", query, "--json")
	if tracer.dataDir != "" {
		command.Env = append(os.Environ(), "KENSAKU_DATA_DIR="+tracer.dataDir)
	}
	output, err := command.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("kensaku alias trace: %w", err)
	}
	var traced struct {
		Interpretation []AliasTrace `json:"interpretation"`
	}
	if err := json.NewDecoder(strings.NewReader(string(output))).Decode(&traced); err != nil {
		return nil, fmt.Errorf("kensaku alias trace: parse output: %w", err)
	}
	return traced.Interpretation, nil
}
