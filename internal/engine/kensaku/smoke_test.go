//go:build !windows

// Live smoke test (01 T11): exercises the adapter against a real
// `kensaku-cli serve` on the bench. It is env-gated so `go test ./...` stays
// offline and CI-safe; run it explicitly:
//
//	ELCI_KENSAKU_SMOKE=1 \
//	ELCI_KENSAKU_URL=http://127.0.0.1:8765 \
//	ELCI_KENSAKU_TOKEN_FILE="$XDG_CONFIG_HOME/kensaku/http.token" \
//	go test ./internal/engine/kensaku -run TestSmoke -v
//
// Absent the env var every smoke test skips. This file is not portable to
// Windows solely because the token path convention differs; the adapter code
// itself is cross-platform.
package kensaku_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
	"github.com/shaheeranser/elci/internal/engine/kensaku"
)

func liveAdapter(t *testing.T) *kensaku.Adapter {
	t.Helper()
	if os.Getenv("ELCI_KENSAKU_SMOKE") != "1" {
		t.Skip("set ELCI_KENSAKU_SMOKE=1 to run the live Kensaku smoke test")
	}
	base := os.Getenv("ELCI_KENSAKU_URL")
	if base == "" {
		t.Fatal("ELCI_KENSAKU_URL is required for the smoke test")
	}
	a, err := kensaku.New(kensaku.Config{
		BaseURL:   base,
		TokenFile: os.Getenv("ELCI_KENSAKU_TOKEN_FILE"),
		Timeout:   15 * time.Second,
	})
	if err != nil {
		t.Fatalf("kensaku.New() error = %v", err)
	}
	return a
}

func TestSmokeState(t *testing.T) {
	a := liveAdapter(t)
	state, err := a.State(context.Background())
	if err != nil {
		t.Fatalf("State() against live engine: %v", err)
	}
	if state.AsOf.IsZero() {
		t.Error("AsOf is zero; live /health should report as_of")
	}
	t.Logf("live state: as_of=%s watcher=%v model=%q", state.AsOf, state.WatcherHealthy, state.Model)
}

func TestSmokeSearchAndSnippet(t *testing.T) {
	a := liveAdapter(t)
	ctx := context.Background()

	resp, err := a.Search(ctx, engine.Filters{Text: "invoice", Limit: 3})
	if err != nil {
		t.Fatalf("Search() against live engine: %v", err)
	}
	if len(resp.Results) == 0 {
		t.Skip("live index has no 'invoice' hits; corpus-dependent")
	}
	top := resp.Results[0]
	t.Logf("live search: %d results, top=%s kind=%s size=%d mtime=%s",
		len(resp.Results), top.Path, top.Kind, top.SizeBytes, top.Mtime)

	snip, err := a.Snippet(ctx, top.Path, 256)
	if err != nil {
		t.Fatalf("Snippet() against live engine: %v", err)
	}
	if len(snip.Text) == 0 {
		t.Error("live snippet came back empty for a search hit")
	}
	if len(snip.Text) > 256 {
		t.Errorf("snippet %d bytes exceeded the 256-byte budget", len(snip.Text))
	}
	t.Logf("live snippet: %d bytes truncated=%v", len(snip.Text), snip.Truncated)
}
