// Package kensaku adapts the Kensaku sidecar to Elçi's five-surface engine
// contract over its loopback HTTP transport (01 R9–R12). Search and State use
// the read-only HTTP surface (GET /search, GET /health); Snippet goes through
// the MCP endpoint (POST /mcp, tools/call read_snippet) because the plain HTTP
// surface has no snippet route. Lifecycle and Capabilities stay at their
// round-1 stance until the sidecar spike proves the daemon's method set.
//
// Wire shapes here are taken from live kensaku-cli 1.0.20 captures (2026-12-06,
// bench): /search returns epoch `modified` + `size` (no kind), /health nests
// watcher health under health.watcher_ok with epoch `as_of`. The adapter maps
// those into the interface types without invention (01 R12).
package kensaku

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
)

// DefaultTimeout bounds a single request; the caller's context deadline still
// wins when it is sooner (01 design: timeout → ErrTimeout).
const DefaultTimeout = 10 * time.Second

// Config wires an adapter. BaseURL is required; the rest have honest defaults.
type Config struct {
	// BaseURL is the loopback root, e.g. "http://127.0.0.1:8765".
	BaseURL string
	// Token is the bearer token from <config>/http.token. Prefer TokenFile so
	// the secret stays out of long-lived config values; Token wins if both set.
	Token string
	// TokenFile is a path to a file holding the token (kept 0600 by Kensaku).
	TokenFile string
	// HTTPClient lets a caller inject a client (tests, timeouts). Nil uses a
	// client with Timeout.
	HTTPClient *http.Client
	// Timeout applies to the default client only.
	Timeout time.Duration
	// OverFetchFactor defaults to engine.DefaultOverFetchFactor (3).
	OverFetchFactor int
	// Compiler defaults to engine.PassthroughCompiler.
	Compiler engine.Compiler
}

// Adapter is the Kensaku-backed engine. It implements Searcher, Snippeter,
// StateReader, LifecycleManager, and CapabilityLister.
type Adapter struct {
	base     string
	token    string
	client   *http.Client
	factor   int
	compiler engine.Compiler
}

// Compile-time proof the adapter satisfies every surface.
var (
	_ engine.Searcher         = (*Adapter)(nil)
	_ engine.Snippeter        = (*Adapter)(nil)
	_ engine.StateReader      = (*Adapter)(nil)
	_ engine.LifecycleManager = (*Adapter)(nil)
	_ engine.CapabilityLister = (*Adapter)(nil)
)

// New validates the config and returns a ready adapter.
func New(cfg Config) (*Adapter, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, errors.New("kensaku: BaseURL is required")
	}
	if _, err := url.Parse(base); err != nil {
		return nil, fmt.Errorf("kensaku: parse base url: %w", err)
	}

	token := cfg.Token
	if token == "" && cfg.TokenFile != "" {
		raw, err := os.ReadFile(cfg.TokenFile)
		if err != nil {
			return nil, engine.NewError("auth", engine.ErrAuthFailed,
				fmt.Errorf("read token file %s: %w", cfg.TokenFile, err))
		}
		token = strings.TrimSpace(string(raw))
	}

	client := cfg.HTTPClient
	if client == nil {
		timeout := cfg.Timeout
		if timeout == 0 {
			timeout = DefaultTimeout
		}
		client = &http.Client{Timeout: timeout}
	}

	factor := cfg.OverFetchFactor
	if factor == 0 {
		factor = engine.DefaultOverFetchFactor
	}
	compiler := cfg.Compiler
	if compiler == nil {
		compiler = engine.PassthroughCompiler{}
	}

	return &Adapter{base: base, token: token, client: client, factor: factor, compiler: compiler}, nil
}

// searchResponse mirrors the observed GET /search JSON: epoch `modified`, `size`
// (not file_size), and no kind field — kind is derived from the extension.
type searchResponse struct {
	AsOf    int64 `json:"as_of"`
	Results []struct {
		Path      string  `json:"path"`
		Score     float64 `json:"score"`
		Size      int64   `json:"size"`
		Modified  int64   `json:"modified"`
		MatchType string  `json:"match_type"`
	} `json:"results"`
	Total    int `json:"total"`
	Returned int `json:"returned"`
}

// Search compiles the filters, over-fetches, then post-filters in Elçi against
// the returned metadata (01 R2, R10). The HTTP surface ignores ext/path/
// modified query parameters (observed 2026-12-06), so correctness is the
// post-filter's job, not the engine's.
func (a *Adapter) Search(ctx context.Context, f engine.Filters) (engine.SearchResponse, error) {
	if err := engine.ContextError(ctx, "search"); err != nil {
		return engine.SearchResponse{}, err
	}
	q := a.compiler.Compile(f)

	params := url.Values{}
	params.Set("q", q.Raw)
	if fetch := engine.OverFetch(f.Limit, a.factor); fetch > 0 {
		params.Set("limit", fmt.Sprint(fetch))
	}

	var resp searchResponse
	if err := a.getJSON(ctx, "search", "/search?"+params.Encode(), &resp); err != nil {
		return engine.SearchResponse{}, err
	}

	results := make([]engine.Result, 0, len(resp.Results))
	for _, r := range resp.Results {
		results = append(results, engine.Result{
			Path:      r.Path,
			Kind:      kindForPath(r.Path),
			SizeBytes: r.Size,
			Mtime:     epochTime(r.Modified),
			Score:     r.Score,
		})
	}
	return engine.SearchResponse{Results: engine.PostFilter(results, f, f.Limit)}, nil
}

// healthResponse mirrors GET /health: top-level epoch `as_of` and a nested
// health object carrying watcher_ok and the index/model state.
type healthResponse struct {
	AsOf   int64 `json:"as_of"`
	Health struct {
		Ok        bool `json:"ok"`
		WatcherOK bool `json:"watcher_ok"`
		State     struct {
			ModelName string `json:"model_name"`
		} `json:"state"`
	} `json:"health"`
}

// State maps the live health fields into the interface State without invention
// (01 R4, R12): as_of and watcher_ok come straight from /health; the model
// string is Kensaku's own model_name. Absent model_name yields empty, not a
// guess.
func (a *Adapter) State(ctx context.Context) (engine.State, error) {
	if err := engine.ContextError(ctx, "state"); err != nil {
		return engine.State{}, err
	}
	var h healthResponse
	if err := a.getJSON(ctx, "state", "/health", &h); err != nil {
		return engine.State{}, err
	}
	return engine.State{
		AsOf:           epochTime(h.AsOf),
		WatcherHealthy: h.Health.WatcherOK,
		Model:          h.Health.State.ModelName,
	}, nil
}

// SetRoots is unsupported until the sidecar spike proves the daemon method set
// (01 T9, R5). The HTTP transport is read-only by design.
func (a *Adapter) SetRoots(ctx context.Context, roots []string) error {
	return unsupported("lifecycle.set_roots")
}

// Rescan is unsupported on this transport (01 T9).
func (a *Adapter) Rescan(ctx context.Context) error {
	return unsupported("lifecycle.rescan")
}

// Progress is unsupported on this transport (01 T9).
func (a *Adapter) Progress(ctx context.Context) (engine.Progress, error) {
	return engine.Progress{}, unsupported("lifecycle.progress")
}

// SetExclusions is unsupported on this transport (01 T9).
func (a *Adapter) SetExclusions(ctx context.Context, prefixes []string) error {
	return unsupported("lifecycle.set_exclusions")
}

// Capabilities reports what a caller can rely on *through this adapter* (D13).
// It is static and never touches the network on purpose: a caller consults
// capabilities precisely when deciding whether a search is worth making, which
// includes the engine-down case. Date and size filters are true because Elçi
// over-fetches and post-filters them even though the HTTP grammar ignores them;
// OCR is false because the adapter returns recorded text and cannot extract at
// runtime. Scripts stay empty until the engine reports coverage it can verify
// (01 T10 — real probing waits on the V3 sidecar spike).
func (a *Adapter) Capabilities(ctx context.Context) (engine.Capabilities, error) {
	if err := engine.ContextError(ctx, "capabilities"); err != nil {
		return engine.Capabilities{}, err
	}
	return engine.Capabilities{
		OCR:         false,
		DateFilters: true,
		SizeFilters: true,
		Scripts:     nil,
	}, nil
}

// getJSON runs a GET and decodes a JSON body, mapping transport and status
// failures onto the interface's typed errors with the stage named (01 R11).
func (a *Adapter) getJSON(ctx context.Context, stage, pathAndQuery string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.base+pathAndQuery, nil)
	if err != nil {
		return engine.NewError(stage, engine.ErrUnreachable, err)
	}
	a.authorize(req)

	resp, err := a.client.Do(req)
	if err != nil {
		return transportError(stage, ctx, err)
	}
	defer resp.Body.Close()

	if err := statusError(stage, resp); err != nil {
		return err
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return transportError(stage, ctx, err)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return engine.NewError(stage, engine.ErrUnreachable,
			fmt.Errorf("decode response: %w", err))
	}
	return nil
}

// authorize attaches the bearer token when one is configured.
func (a *Adapter) authorize(req *http.Request) {
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
}

// statusError maps HTTP codes onto the failure classes (01 design: 401 →
// AuthFailed, 503 → Unreachable). Other 5xx are unreachable; other 4xx are
// surfaced as auth-class refusals so callers see a typed error, not a body.
func statusError(stage string, resp *http.Response) error {
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return engine.NewError(stage, engine.ErrAuthFailed,
			fmt.Errorf("http %d", resp.StatusCode))
	case resp.StatusCode == http.StatusServiceUnavailable:
		return engine.NewError(stage, engine.ErrUnreachable,
			fmt.Errorf("http %d (engine loading)", resp.StatusCode))
	case resp.StatusCode >= 500:
		return engine.NewError(stage, engine.ErrUnreachable,
			fmt.Errorf("http %d", resp.StatusCode))
	default:
		return engine.NewError(stage, engine.ErrUnreachable,
			fmt.Errorf("http %d", resp.StatusCode))
	}
}

// transportError classifies a client.Do error: a fired context deadline or an
// HTTP client timeout is ErrTimeout; everything else (connection refused,
// DNS) is ErrUnreachable.
func transportError(stage string, ctx context.Context, err error) error {
	if cerr := engine.ContextError(ctx, stage); cerr != nil {
		return cerr
	}
	var netErr interface{ Timeout() bool }
	if errors.As(err, &netErr) && netErr.Timeout() {
		return engine.NewError(stage, engine.ErrTimeout, err)
	}
	return engine.NewError(stage, engine.ErrUnreachable, err)
}

// unsupported builds the typed-unsupported error with the surface named.
func unsupported(stage string) error {
	return engine.NewError(stage, engine.ErrUnsupported, nil)
}

// epochTime converts Kensaku's epoch-seconds field to UTC; zero stays the zero
// time so the post-filter treats it as missing metadata (fail-open).
func epochTime(sec int64) time.Time {
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0).UTC()
}

// kindForPath derives the coarse Kind from the extension, since /search does
// not report one.
func kindForPath(p string) engine.Kind {
	switch strings.ToLower(path.Ext(p)) {
	case ".pdf":
		return engine.KindPDF
	case ".ods", ".xlsx", ".xls", ".csv":
		return engine.KindSpreadsheet
	default:
		return engine.KindText
	}
}
