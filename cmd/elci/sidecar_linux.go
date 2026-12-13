package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/control"
	"github.com/shaheeranser/elci/internal/engine"
	"github.com/shaheeranser/elci/internal/engine/kensaku"
	"github.com/shaheeranser/elci/internal/engine/sidecar"
)

type kensakuProbe struct{ settings config.Config }

func (probe kensakuProbe) State(ctx context.Context) (engine.State, error) {
	cfg := kensaku.Config{BaseURL: probe.settings.EngineURL, TokenFile: probe.settings.EngineTokenFile}
	adapter, err := kensaku.New(cfg)
	if errors.Is(err, os.ErrNotExist) {
		// A managed instance may not have created its token yet. A probe
		// without it still distinguishes a closed port from an occupied one.
		cfg.TokenFile = ""
		adapter, err = kensaku.New(cfg)
	}
	if err != nil {
		return engine.State{}, err
	}
	return adapter.State(ctx)
}

func managedKensaku(settings config.Config, binary, dataDir string, stderr io.Writer) (sidecar.Supervisor, error) {
	endpoint, err := url.Parse(settings.EngineURL)
	if err != nil || endpoint.Scheme != "http" || endpoint.Hostname() != "127.0.0.1" ||
		(endpoint.Path != "" && endpoint.Path != "/") {
		return sidecar.Supervisor{}, errors.New("managed Kensaku requires an HTTP base URL on 127.0.0.1")
	}
	port, err := strconv.Atoi(endpoint.Port())
	if err != nil || port < 1 || port > 65535 {
		return sidecar.Supervisor{}, errors.New("managed Kensaku requires an explicit port between 1 and 65535")
	}
	if !filepath.IsAbs(dataDir) {
		return sidecar.Supervisor{}, errors.New("managed Kensaku requires an absolute data directory")
	}
	executable, err := exec.LookPath(binary)
	if err != nil {
		return sidecar.Supervisor{}, fmt.Errorf("find Kensaku CLI: %w", err)
	}
	return sidecar.Supervisor{
		Probe: kensakuProbe{settings},
		Start: func(ctx context.Context) (sidecar.Child, error) {
			if err := os.MkdirAll(dataDir, 0700); err != nil {
				return nil, err
			}
			cmd := exec.CommandContext(ctx, "nice", "-n", "10", "--", executable, "serve", "--port", endpoint.Port())
			cmd.Env = append(os.Environ(), "KENSAKU_DATA_DIR="+dataDir)
			cmd.Stdout = stderr
			cmd.Stderr = stderr
			if err := cmd.Start(); err != nil {
				return nil, err
			}
			return cmd, nil
		},
	}, nil
}

// engineTracer adapts the Kensaku CLI trace to the control plane's tracer.
type engineTracer struct{ tracer *kensaku.CLITracer }

func (adapter engineTracer) TraceAliases(ctx context.Context, query string) ([]control.AliasTrace, error) {
	entries, err := adapter.tracer.TraceAliases(ctx, query)
	if err != nil {
		return nil, err
	}
	traces := make([]control.AliasTrace, len(entries))
	for index, entry := range entries {
		traces[index] = control.AliasTrace{Kind: entry.Kind, Label: entry.Label, Source: entry.Source}
	}
	return traces, nil
}
