package main

import (
	"io"
	"path/filepath"
	"testing"

	"github.com/shaheeranser/elci/internal/config"
)

func TestManagedSidecarRequiresExplicitLocalEndpoint(t *testing.T) {
	for _, endpoint := range []string{
		"https://127.0.0.1:8765", "http://192.0.2.1:8765",
		"http://127.0.0.1:0", "http://127.0.0.1:8765/prefix",
	} {
		settings := config.Config{EngineURL: endpoint}
		if _, err := managedKensaku(settings, "fixture-binary", t.TempDir(), io.Discard); err == nil {
			t.Errorf("managed launcher accepted %s", endpoint)
		}
	}
	settings := config.Config{EngineURL: "http://127.0.0.1:8765"}
	if _, err := managedKensaku(settings, "fixture-binary", filepath.Join("relative", "data"), io.Discard); err == nil {
		t.Error("managed launcher accepted a relative data directory")
	}
}
