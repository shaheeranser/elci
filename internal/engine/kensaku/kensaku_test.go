package kensaku_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/shaheeranser/elci/internal/engine"
	"github.com/shaheeranser/elci/internal/engine/kensaku"
)

// The testdata files are shape-exact captures from a live kensaku-cli 1.0.20
// `serve` on 2026-12-06 (absolute home roots rewritten to /docs), so the
// adapter is tested against the real wire, not an invented one.
func fixture(t testing.TB, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return raw
}

// snippetSSE mirrors POST /mcp tools/call read_snippet, SSE-framed. It is
// inlined because the capture is a two-part frame (event + data) that is
// clearer here than as a file with trailing-newline sensitivity.
const snippetSSE = "event: message\n" +
	`data: {"id":3,"jsonrpc":"2.0","result":{"content":[{"text":"{\"line_end\":13,\"line_start\":1,\"path\":\"/docs/a.pdf\",\"text\":\"INVOICE INVOICE INVOICE\",\"token_budget\":32,\"truncated\":true}","type":"text"}],"isError":false}}` +
	"\n\n"

func newAdapter(t *testing.T, h http.Handler) *kensaku.Adapter {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	a, err := kensaku.New(kensaku.Config{BaseURL: srv.URL, Token: "secret"})
	if err != nil {
		t.Fatalf("kensaku.New() error = %v", err)
	}
	return a
}

func TestSearchMapsLiveShape(t *testing.T) {
	var gotAuth string
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Path != "/search" {
			t.Errorf("path = %q, want /search", r.URL.Path)
		}
		if r.URL.Query().Get("q") != "invoice" {
			t.Errorf("q = %q, want invoice", r.URL.Query().Get("q"))
		}
		w.Write(fixture(t, "search.json"))
	}))

	resp, err := a.Search(context.Background(), engine.Filters{Text: "invoice", Limit: 2})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if gotAuth != "Bearer secret" {
		t.Errorf("Authorization = %q, want the bearer token", gotAuth)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("got %d results, want 2", len(resp.Results))
	}
	top := resp.Results[0]
	if top.Path != "/docs/Documents/Work/Inspirit360_Invoice_Esticore.pdf" {
		t.Errorf("top path = %q", top.Path)
	}
	if top.Kind != engine.KindPDF {
		t.Errorf("top kind = %q, want pdf (derived from .pdf)", top.Kind)
	}
	if top.SizeBytes != 27759 {
		t.Errorf("top size = %d, want 27759 (from the `size` field)", top.SizeBytes)
	}
	if want := time.Unix(1789143548, 0).UTC(); !top.Mtime.Equal(want) {
		t.Errorf("top mtime = %s, want epoch-mapped %s", top.Mtime, want)
	}
}

// TestSearchOverFetchesAndPostFilters proves the D13 contract end to end: the
// engine ignores the ext filter (as the live HTTP surface does), but Elçi asks
// for limit×3 and keeps only the .pdf results.
func TestSearchOverFetchesAndPostFilters(t *testing.T) {
	var gotLimit string
	body := `{"as_of":1,"results":[
		{"path":"/docs/keep.pdf","score":0.9,"size":1000,"modified":1789143548},
		{"path":"/docs/drop.txt","score":0.8,"size":1000,"modified":1789143548},
		{"path":"/docs/keep2.pdf","score":0.7,"size":1000,"modified":1789143548},
		{"path":"/docs/drop2.txt","score":0.6,"size":1000,"modified":1789143548}
	],"total":4,"returned":4}`
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotLimit = r.URL.Query().Get("limit")
		w.Write([]byte(body))
	}))

	resp, err := a.Search(context.Background(), engine.Filters{Extensions: []string{".pdf"}, Limit: 2})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if gotLimit != "6" {
		t.Errorf("over-fetch limit = %q, want 6 (2×3)", gotLimit)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("got %d results after post-filter, want 2", len(resp.Results))
	}
	for _, r := range resp.Results {
		if !strings.HasSuffix(r.Path, ".pdf") {
			t.Errorf("%s survived the .pdf post-filter", r.Path)
		}
	}
}

func TestSearchUnauthorizedIsAuthFailed(t *testing.T) {
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusUnauthorized)
	}))
	_, err := a.Search(context.Background(), engine.Filters{Text: "x"})
	if !errors.Is(err, engine.ErrAuthFailed) {
		t.Fatalf("error = %v, want ErrAuthFailed for 401", err)
	}
	assertStage(t, err, "search")
}

func TestSearchServiceUnavailableIsUnreachable(t *testing.T) {
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "loading", http.StatusServiceUnavailable)
	}))
	_, err := a.Search(context.Background(), engine.Filters{Text: "x"})
	if !errors.Is(err, engine.ErrUnreachable) {
		t.Fatalf("error = %v, want ErrUnreachable for 503", err)
	}
	assertStage(t, err, "search")
}

func TestSearchDeadlineIsTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.Write([]byte(`{"results":[]}`))
	}))
	t.Cleanup(srv.Close)
	a, err := kensaku.New(kensaku.Config{BaseURL: srv.URL, Token: "x"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	_, err = a.Search(ctx, engine.Filters{Text: "x"})
	if !errors.Is(err, engine.ErrTimeout) {
		t.Fatalf("error = %v, want ErrTimeout for a fired deadline", err)
	}
	assertStage(t, err, "search")
}

func TestSearchConnectionRefusedIsUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := srv.URL
	srv.Close() // nothing listening now
	a, err := kensaku.New(kensaku.Config{BaseURL: url, TokenFile: "", Token: "x"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = a.Search(context.Background(), engine.Filters{Text: "x"})
	if !errors.Is(err, engine.ErrUnreachable) {
		t.Fatalf("error = %v, want ErrUnreachable on connection refused", err)
	}
}

// TestStateMapsCapturedHealth is T8: the captured /health fixture maps into the
// interface State with no invention (epoch as_of, watcher_ok → WatcherHealthy,
// model_name → Model).
func TestStateMapsCapturedHealth(t *testing.T) {
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("path = %q, want /health", r.URL.Path)
		}
		w.Write(fixture(t, "health.json"))
	}))
	state, err := a.State(context.Background())
	if err != nil {
		t.Fatalf("State() error = %v", err)
	}
	if want := time.Unix(1796576264, 0).UTC(); !state.AsOf.Equal(want) {
		t.Errorf("AsOf = %s, want %s", state.AsOf, want)
	}
	if state.WatcherHealthy {
		t.Error("WatcherHealthy = true, but the fixture has watcher_ok:false")
	}
	if state.Model != "potion-base-8M" {
		t.Errorf("Model = %q, want potion-base-8M", state.Model)
	}
}

// TestCapturedStateLacksWatcherAndAsOf documents why State reads /health, not
// `kensaku-cli state --json` (T8): the state command's capture has
// last_reconcile but neither as_of nor watcher_ok, so mapping State from it
// would invent two fields. If Kensaku later adds them, this test fails and the
// adapter can be simplified — the failure would be the signal, not a surprise.
func TestCapturedStateLacksWatcherAndAsOf(t *testing.T) {
	var raw map[string]any
	if err := json.Unmarshal(fixture(t, "state.json"), &raw); err != nil {
		t.Fatalf("decode state.json: %v", err)
	}
	for _, absent := range []string{"as_of", "watcher_ok"} {
		if _, present := raw[absent]; present {
			t.Errorf("state.json now has %q; State can map from state directly and this assumption is stale", absent)
		}
	}
	if _, present := raw["last_reconcile"]; !present {
		t.Error("state.json lost last_reconcile; the freshness field moved")
	}
	if raw["model_name"] != "potion-base-8M" {
		t.Errorf("state.json model_name = %v, want potion-base-8M", raw["model_name"])
	}
}

func TestSnippetDecodesSSEPayload(t *testing.T) {
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" || r.Method != http.MethodPost {
			t.Errorf("got %s %s, want POST /mcp", r.Method, r.URL.Path)
		}
		var body struct {
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		if body.Params.Name != "read_snippet" {
			t.Errorf("tool = %q, want read_snippet", body.Params.Name)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(snippetSSE))
	}))
	snip, err := a.Snippet(context.Background(), "/docs/a.pdf", 12)
	if err != nil {
		t.Fatalf("Snippet() error = %v", err)
	}
	if snip.Path != "/docs/a.pdf" {
		t.Errorf("path = %q", snip.Path)
	}
	if len(snip.Text) > 12 {
		t.Errorf("text = %q (%d bytes), want ≤12-byte budget", snip.Text, len(snip.Text))
	}
	if !snip.Truncated {
		t.Error("Truncated = false, want true")
	}
}

func TestSnippetNotFoundIsTyped(t *testing.T) {
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("event: message\n" +
			`data: {"error":{"code":-32602,"message":"Invalid params: path is not part of the index"},"id":4,"jsonrpc":"2.0"}` +
			"\n\n"))
	}))
	_, err := a.Snippet(context.Background(), "/no/such.pdf", 64)
	if !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("error = %v, want ErrNotFound", err)
	}
	assertStage(t, err, "snippet")
}

func TestLifecycleIsTypedUnsupported(t *testing.T) {
	a := newAdapter(t, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	ctx := context.Background()
	if err := a.SetRoots(ctx, []string{"/x"}); !errors.Is(err, engine.ErrUnsupported) {
		t.Errorf("SetRoots = %v, want ErrUnsupported", err)
	}
	if err := a.Rescan(ctx); !errors.Is(err, engine.ErrUnsupported) {
		t.Errorf("Rescan = %v, want ErrUnsupported", err)
	}
	if _, err := a.Progress(ctx); !errors.Is(err, engine.ErrUnsupported) {
		t.Errorf("Progress = %v, want ErrUnsupported", err)
	}
	if err := a.SetExclusions(ctx, []string{"/x"}); !errors.Is(err, engine.ErrUnsupported) {
		t.Errorf("SetExclusions = %v, want ErrUnsupported", err)
	}
}

func TestCapabilitiesAreHonest(t *testing.T) {
	// Capabilities is static: no server needed, and it must work engine-down.
	a, err := kensaku.New(kensaku.Config{BaseURL: "http://127.0.0.1:1", Token: "x"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	caps, err := a.Capabilities(context.Background())
	if err != nil {
		t.Fatalf("Capabilities() error = %v", err)
	}
	if caps.OCR {
		t.Error("OCR = true; the adapter cannot extract at runtime")
	}
	if !caps.DateFilters || !caps.SizeFilters {
		t.Errorf("date/size filters = %v/%v, want true (post-filter honours them)",
			caps.DateFilters, caps.SizeFilters)
	}
	if len(caps.Scripts) != 0 {
		t.Errorf("Scripts = %v, want empty until the engine reports verifiable coverage", caps.Scripts)
	}
}

func TestNewRequiresBaseURL(t *testing.T) {
	if _, err := kensaku.New(kensaku.Config{}); err == nil {
		t.Fatal("New() with no BaseURL returned nil error")
	}
}

func TestNewMissingTokenFileIsAuthFailed(t *testing.T) {
	_, err := kensaku.New(kensaku.Config{BaseURL: "http://127.0.0.1:1", TokenFile: "/no/such/token"})
	if !errors.Is(err, engine.ErrAuthFailed) {
		t.Fatalf("error = %v, want ErrAuthFailed for a missing token file", err)
	}
}

func assertStage(t *testing.T, err error, want string) {
	t.Helper()
	var engErr *engine.Error
	if !errors.As(err, &engErr) {
		t.Fatalf("error %v is not an *engine.Error", err)
	}
	if engErr.Stage != want {
		t.Errorf("stage = %q, want %q", engErr.Stage, want)
	}
}

// TestSnippetJSONMode decodes a bare-JSON (non-SSE) MCP response, the other
// transport shape Kensaku's endpoint may use.
func TestSnippetJSONMode(t *testing.T) {
	body := `{"id":1,"jsonrpc":"2.0","result":{"content":[{"type":"text","text":"{\"path\":\"/docs/a.txt\",\"text\":\"hello world\",\"truncated\":false}"}],"isError":false}}`
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(body))
	}))
	snip, err := a.Snippet(context.Background(), "/docs/a.txt", 64)
	if err != nil {
		t.Fatalf("Snippet() JSON mode error = %v", err)
	}
	if snip.Text != "hello world" || snip.Truncated {
		t.Errorf("snippet = %+v, want the whole short text untruncated", snip)
	}
}

// TestSnippetBudgetEdges covers the over-budget refusal and the rune-safe
// clip. The token floor (32) would otherwise return 128 bytes for a tiny
// budget, so the adapter must re-clip without splitting a multibyte rune —
// Urdu text is the case that matters.
func TestSnippetBudgetEdges(t *testing.T) {
	urdu := `{"id":1,"jsonrpc":"2.0","result":{"content":[{"type":"text","text":"{\"path\":\"/docs/u.txt\",\"text\":\"روزنامچہ\",\"truncated\":false}"}],"isError":false}}`
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(urdu))
	}))

	if _, err := a.Snippet(context.Background(), "/docs/u.txt", 0); !errors.Is(err, engine.ErrOverBudget) {
		t.Errorf("zero budget = %v, want ErrOverBudget", err)
	}
	if _, err := a.Snippet(context.Background(), "/docs/u.txt", -5); !errors.Is(err, engine.ErrOverBudget) {
		t.Errorf("negative budget = %v, want ErrOverBudget", err)
	}

	// 3 bytes lands mid-rune of the first Urdu letter (2 bytes each): the clip
	// must back off to a rune boundary, yielding one character, not invalid UTF-8.
	snip, err := a.Snippet(context.Background(), "/docs/u.txt", 3)
	if err != nil {
		t.Fatalf("Snippet() error = %v", err)
	}
	if !utf8.ValidString(snip.Text) {
		t.Errorf("clipped text %q is not valid UTF-8", snip.Text)
	}
	if len(snip.Text) > 3 {
		t.Errorf("clipped text %q is %d bytes, budget was 3", snip.Text, len(snip.Text))
	}
}

// TestSearchWithoutLimitOmitsLimitParam checks the zero-limit path: the caller
// asked for the engine default, so no over-fetch is applied.
func TestSearchWithoutLimitOmitsLimitParam(t *testing.T) {
	var present bool
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, present = r.URL.Query()["limit"]
		w.Write([]byte(`{"results":[]}`))
	}))
	if _, err := a.Search(context.Background(), engine.Filters{Text: "x"}); err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if present {
		t.Error("limit param sent for a zero-limit (engine-default) request")
	}
}

func TestKindForSpreadsheet(t *testing.T) {
	a := newAdapter(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"results":[{"path":"/docs/budget.xlsx","score":1,"size":10,"modified":1}]}`))
	}))
	resp, err := a.Search(context.Background(), engine.Filters{Text: "budget"})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(resp.Results) != 1 || resp.Results[0].Kind != engine.KindSpreadsheet {
		t.Errorf("kind = %v, want spreadsheet for .xlsx", resp.Results[0].Kind)
	}
}
