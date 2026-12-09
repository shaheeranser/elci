package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadPrecedence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.json")
	if err := os.WriteFile(path, []byte(`{"engine_url":"http://localhost:9000","model_keep_alive":"1m"}`), 0600); err != nil {
		t.Fatal(err)
	}
	lookup := func(key string) (string, bool) {
		values := map[string]string{
			"ELCI_CONFIG":     "unused",
			"ELCI_ENGINE_URL": "http://localhost:9001",
			"ELCI_MODEL_URL":  "http://localhost:9002",
		}
		value, ok := values[key]
		return value, ok
	}
	engine := "http://localhost:9003"
	config, err := Load(dir, lookup, Overrides{Path: path, EngineURL: &engine})
	if err != nil {
		t.Fatal(err)
	}
	if config.EngineURL != engine || config.ModelURL != "http://localhost:9002" ||
		config.ModelKeepAlive != "1m" || config.EngineTokenFile != Default(dir).EngineTokenFile {
		t.Fatalf("unexpected precedence: %+v", config)
	}
}

func TestLoadAndSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "elci", "config.json")
	lookup := func(string) (string, bool) { return "", false }
	model := "http://localhost:9001"
	first, err := Load(dir, lookup, Overrides{ModelURL: &model})
	if err != nil || first.ModelURL != model {
		t.Fatalf("first load: %+v, %v", first, err)
	}
	second, err := Load(dir, lookup, Overrides{})
	if err != nil || second.ModelURL != Default(dir).ModelURL {
		t.Fatalf("second load: %+v, %v", second, err)
	}
	if err := Save(path, first); err != nil {
		t.Fatal(err)
	}
	stored, err := Load(dir, lookup, Overrides{})
	if err != nil || stored.ModelURL != model {
		t.Fatalf("saved load: %+v, %v", stored, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("config mode: %v", info.Mode().Perm())
	}
}

func TestLoadReportsInvalidSettings(t *testing.T) {
	dir := t.TempDir()
	lookup := func(string) (string, bool) { return "", false }
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"engine_url":"invalid","model_keep_alive":"invalid"}`), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir, lookup, Overrides{Path: path})
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "engine_url") ||
		!strings.Contains(err.Error(), "model_keep_alive") {
		t.Fatalf("wanted both named settings and path in error, got %v", err)
	}
}
