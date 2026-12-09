package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConcurrentFirstRunKeepsOverridesOutOfPersistedDefaults(t *testing.T) {
	dir := t.TempDir()
	lookup := func(string) (string, bool) { return "", false }
	type result struct {
		modelID string
		config  Config
		err     error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for _, modelID := range []string{"first", "second"} {
		go func(modelID string) {
			<-start
			config, err := Load(dir, lookup, Overrides{ModelID: &modelID})
			results <- result{modelID, config, err}
		}(modelID)
	}
	close(start)
	for i := 0; i < 2; i++ {
		got := <-results
		if got.err != nil || got.config.ModelID != got.modelID {
			t.Errorf("load for %q got %q, %v", got.modelID, got.config.ModelID, got.err)
		}
	}
	stored, err := Load(dir, lookup, Overrides{})
	if err != nil || stored.ModelID != Default(dir).ModelID {
		t.Fatalf("persisted defaults contain an override: %q, %v", stored.ModelID, err)
	}
	info, err := os.Stat(filepath.Join(dir, "elci", "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("config permissions = %v, want 0600", info.Mode().Perm())
	}
}
