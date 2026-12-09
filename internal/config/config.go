// Package config loads and persists the orchestrator's settings.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Config struct {
	EngineURL       string  `json:"engine_url"`
	EngineTokenFile string  `json:"engine_token_file"`
	ModelURL        string  `json:"model_url"`
	ModelID         string  `json:"model_id,omitempty"`
	ModelKeepAlive  string  `json:"model_keep_alive"`
	Aliases         []Alias `json:"aliases,omitempty"`
}

type Alias struct {
	Term      string `json:"term"`
	Expansion string `json:"expansion"`
	Scope     string `json:"scope,omitempty"`
	Confirmed bool   `json:"confirmed"`
}

// Overrides holds explicitly set CLI flags. A pointer preserves an explicit empty value.
type Overrides struct {
	Path            string
	EngineURL       *string
	EngineTokenFile *string
	ModelURL        *string
	ModelID         *string
	ModelKeepAlive  *string
}

func Default(configDir string) Config {
	return Config{
		EngineURL:       "http://127.0.0.1:8765",
		EngineTokenFile: filepath.Join(configDir, "kensaku", "http.token"),
		ModelURL:        "http://127.0.0.1:8081",
		ModelKeepAlive:  "5m",
	}
}

// Load applies CLI, environment, file, and default values in precedence order.
// A newly published file holds defaults so transient flags and environment do not persist.
func Load(configDir string, lookupEnv func(string) (string, bool), flags Overrides) (Config, error) {
	path := flags.Path
	if path == "" {
		path, _ = lookupEnv("ELCI_CONFIG")
	}
	if path == "" {
		path = filepath.Join(configDir, "elci", "config.json")
	}
	defaults := Default(configDir)
	resolved, err := resolve(path, defaults, lookupEnv, flags)
	if !errors.Is(err, os.ErrNotExist) {
		return resolved, err
	}

	resolved = defaults
	overlay(&resolved, lookupEnv, flags)
	if err := resolved.Validate(); err != nil {
		return Config{}, fmt.Errorf("config %s: %w", path, err)
	}
	if err := write(path, defaults, true); errors.Is(err, os.ErrExist) {
		return resolve(path, defaults, lookupEnv, flags)
	} else if err != nil {
		return Config{}, fmt.Errorf("create config %s: %w", path, err)
	}
	return resolved, nil
}

func resolve(path string, config Config, lookupEnv func(string) (string, bool), flags Overrides) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	decoded := &config
	if err := decoder.Decode(&decoded); err != nil {
		return Config{}, fmt.Errorf("decode config %s: %w", path, err)
	}
	if decoded == nil {
		return Config{}, fmt.Errorf("config %s must contain a JSON object", path)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config %s must contain one JSON object", path)
	}
	overlay(&config, lookupEnv, flags)
	if err := config.Validate(); err != nil {
		return Config{}, fmt.Errorf("config %s: %w", path, err)
	}
	return config, nil
}

func overlay(config *Config, lookupEnv func(string) (string, bool), flags Overrides) {
	for _, setting := range []struct {
		env   string
		value *string
		flag  *string
	}{
		{"ELCI_ENGINE_URL", &config.EngineURL, flags.EngineURL},
		{"ELCI_ENGINE_TOKEN_FILE", &config.EngineTokenFile, flags.EngineTokenFile},
		{"ELCI_MODEL_URL", &config.ModelURL, flags.ModelURL},
		{"ELCI_MODEL_ID", &config.ModelID, flags.ModelID},
		{"ELCI_MODEL_KEEP_ALIVE", &config.ModelKeepAlive, flags.ModelKeepAlive},
	} {
		if value, found := lookupEnv(setting.env); found {
			*setting.value = value
		}
		if setting.flag != nil {
			*setting.value = *setting.flag
		}
	}
}

func (config Config) Validate() error {
	var problems []error
	for _, endpoint := range []struct{ name, value string }{
		{"engine_url", config.EngineURL},
		{"model_url", config.ModelURL},
	} {
		address, err := url.Parse(endpoint.value)
		if err != nil || address.Hostname() == "" || address.User != nil ||
			(address.Scheme != "http" && address.Scheme != "https") ||
			address.RawQuery != "" || address.Fragment != "" {
			problems = append(problems, fmt.Errorf("%s must be an HTTP(S) base URL without credentials, query, or fragment", endpoint.name))
		}
	}
	if duration, err := time.ParseDuration(config.ModelKeepAlive); err != nil || duration < 0 {
		problems = append(problems, errors.New("model_keep_alive must be a nonnegative duration"))
	}
	for index, alias := range config.Aliases {
		if strings.TrimSpace(alias.Term) == "" ||
			(strings.TrimSpace(alias.Expansion) == "" && strings.TrimSpace(alias.Scope) == "") {
			problems = append(problems, fmt.Errorf("aliases[%d] needs a term and an expansion or scope", index))
		}
	}
	return errors.Join(problems...)
}

func Save(path string, config Config) error {
	if err := config.Validate(); err != nil {
		return fmt.Errorf("config %s: %w", path, err)
	}
	if err := write(path, config, false); err != nil {
		return fmt.Errorf("save config %s: %w", path, err)
	}
	return nil
}

func write(path string, config Config, firstRun bool) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".elci-config-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	writeErr := encoder.Encode(config)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if firstRun {
		// Publish only if no concurrent first run has already created the file.
		return os.Link(file.Name(), path)
	}
	return os.Rename(file.Name(), path)
}
