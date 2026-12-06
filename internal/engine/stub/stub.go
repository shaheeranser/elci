// Package stub is the fixture-backed engine: it implements all five
// surfaces of the engine contract deterministically, with no network and no
// sidecar, so everything above the interface is testable offline
// (00 T5, 01 R7). Fixtures are committed synthetic documents only.
package stub

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
)

//go:embed fixtures.json
var fixturesJSON []byte

// MaxSnippetBytes caps any excerpt the stub will produce. A request above
// the cap is over budget by definition and fails with engine.ErrOverBudget,
// exercising the typed over-budget path without a sidecar (01 R3).
const MaxSnippetBytes = 4096

// DefaultLimit is the result cap applied when Filters.Limit is zero.
const DefaultLimit = 20

// fixtureDoc is one synthetic document. NameTerms carries the search terms
// the engine's index associates with the file name, standing in for the
// real engine's name index.
type fixtureDoc struct {
	Path      string      `json:"path"`
	Kind      engine.Kind `json:"kind"`
	SizeBytes int64       `json:"size_bytes"`
	Mtime     time.Time   `json:"mtime"`
	NameTerms string      `json:"name_terms"`
	Content   string      `json:"content"`
}

// Engine is the stub engine. Docs are immutable after New; lifecycle state
// is guarded because tests exercise it from any order.
type Engine struct {
	docs []fixtureDoc
	asOf time.Time

	mu         sync.Mutex
	roots      []string
	exclusions []string
	progress   engine.Progress
}

// New decodes the committed fixtures. A decode failure is a programmer
// error (the fixture file is committed), but it is still returned as an
// error so the caller decides how loud to be.
func New() (*Engine, error) {
	var docs []fixtureDoc
	if err := json.Unmarshal(fixturesJSON, &docs); err != nil {
		return nil, fmt.Errorf("stub: decode fixtures: %w", err)
	}
	if len(docs) == 0 {
		return nil, errors.New("stub: fixtures are empty")
	}

	var asOf time.Time
	for _, doc := range docs {
		if doc.Mtime.After(asOf) {
			asOf = doc.Mtime
		}
	}
	return &Engine{docs: docs, asOf: asOf}, nil
}

// Search ranks fixture docs deterministically: a name match outranks a
// content match, and ties break by path so results are stable across runs.
// Filters are honoured exactly — they are code here, not grammar (01
// design) — which is what makes the stub a trustworthy oracle for
// post-filter tests.
func (e *Engine) Search(ctx context.Context, f engine.Filters) (engine.SearchResponse, error) {
	if err := engine.ContextError(ctx, "search"); err != nil {
		return engine.SearchResponse{}, err
	}

	roots, exclusions := e.lifecycleSnapshot()
	extSet := extensionSet(f.Extensions)
	limit := f.Limit
	if limit == 0 {
		limit = DefaultLimit
	}

	var results []engine.Result
	for _, doc := range e.docs {
		if len(roots) > 0 && !underAny(doc.Path, roots) {
			continue
		}
		if underAny(doc.Path, exclusions) {
			continue
		}
		if !matchesFilters(doc, f, extSet) {
			continue
		}
		score := scoreDoc(doc, f.Text)
		if score < 0 {
			continue
		}
		results = append(results, engine.Result{
			Path:      doc.Path,
			Kind:      doc.Kind,
			SizeBytes: doc.SizeBytes,
			Mtime:     doc.Mtime,
			Score:     score,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].Path < results[j].Path
	})

	if len(results) > limit {
		results = results[:limit]
	}
	return engine.SearchResponse{Results: results}, nil
}

// Snippet returns the fixture's recorded content, truncated to the budget.
// A budget above MaxSnippetBytes is refused as over budget; an unknown path
// is ErrNotFound with the stage named (01 R3).
func (e *Engine) Snippet(ctx context.Context, docPath string, budgetBytes int) (engine.Snippet, error) {
	if err := engine.ContextError(ctx, "snippet"); err != nil {
		return engine.Snippet{}, err
	}
	if budgetBytes < 0 {
		return engine.Snippet{}, fmt.Errorf("stub: snippet budget %d is negative", budgetBytes)
	}
	if budgetBytes > MaxSnippetBytes {
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrOverBudget,
			fmt.Errorf("budget %d exceeds the %d-byte cap", budgetBytes, MaxSnippetBytes))
	}

	for _, doc := range e.docs {
		if doc.Path != docPath {
			continue
		}
		text := doc.Content
		truncated := false
		if len(text) > budgetBytes {
			text = text[:budgetBytes]
			truncated = true
		}
		return engine.Snippet{Path: doc.Path, Text: text, Truncated: truncated}, nil
	}
	return engine.Snippet{}, engine.NewError("snippet", engine.ErrNotFound,
		fmt.Errorf("no fixture at %s", docPath))
}

// State reports the fixture-derived index freshness, a healthy watcher, and
// the interface version the stub speaks (01 R4: no invention — the values
// come from the fixtures, and the model string says "stub").
func (e *Engine) State(ctx context.Context) (engine.State, error) {
	if err := engine.ContextError(ctx, "state"); err != nil {
		return engine.State{}, err
	}
	return engine.State{
		AsOf:           e.asOf,
		WatcherHealthy: true,
		Model:          fmt.Sprintf("stub-engine/iface-v%d", engine.InterfaceVersion),
	}, nil
}

// SetRoots replaces the index roots. An empty list is a caller bug, not an
// engine failure class, so it is refused with a plain error.
func (e *Engine) SetRoots(ctx context.Context, roots []string) error {
	if err := engine.ContextError(ctx, "lifecycle.set_roots"); err != nil {
		return err
	}
	cleaned := trimAll(roots)
	if len(cleaned) == 0 {
		return errors.New("stub: SetRoots requires at least one root")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.roots = cleaned
	return nil
}

// Rescan marks the whole fixture set scanned. The stub does no real work;
// the surface exists so supervision logic has something to drive.
func (e *Engine) Rescan(ctx context.Context) error {
	if err := engine.ContextError(ctx, "lifecycle.rescan"); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.progress = engine.Progress{Running: false, Done: len(e.docs), Total: len(e.docs)}
	return nil
}

// Progress reports the state of the last rescan.
func (e *Engine) Progress(ctx context.Context) (engine.Progress, error) {
	if err := engine.ContextError(ctx, "lifecycle.progress"); err != nil {
		return engine.Progress{}, err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.progress, nil
}

// SetExclusions replaces the exclusion prefixes; an empty list clears them.
func (e *Engine) SetExclusions(ctx context.Context, prefixes []string) error {
	if err := engine.ContextError(ctx, "lifecycle.set_exclusions"); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.exclusions = trimAll(prefixes)
	return nil
}

// Capabilities reports what the stub can honestly do. OCR is false: fixture
// text is recorded metadata, not something the stub can extract at runtime
// (01 R6 — honest false beats an optimistic guess).
func (e *Engine) Capabilities(ctx context.Context) (engine.Capabilities, error) {
	if err := engine.ContextError(ctx, "capabilities"); err != nil {
		return engine.Capabilities{}, err
	}
	return engine.Capabilities{
		OCR:         false,
		DateFilters: true,
		SizeFilters: true,
		Scripts:     []string{"latin", "arabic"},
	}, nil
}

func (e *Engine) lifecycleSnapshot() (roots, exclusions []string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]string(nil), e.roots...), append([]string(nil), e.exclusions...)
}

// scoreDoc returns the linear score for a text query: 2 for a name hit, 1
// for a content hit, -1 when the document does not match at all. A filter-
// only query (empty text) scores everything 0 so results order by path.
// Urdu is matched codepoint-exact because strings.ToLower is a no-op on the
// Arabic block, which is exactly the 02-taskset comparison rule.
func scoreDoc(doc fixtureDoc, text string) float64 {
	if text == "" {
		return 0
	}
	needle := strings.ToLower(text)
	if strings.Contains(strings.ToLower(path.Base(doc.Path)+" "+doc.NameTerms), needle) {
		return 2
	}
	if strings.Contains(strings.ToLower(doc.Content), needle) {
		return 1
	}
	return -1
}

func matchesFilters(doc fixtureDoc, f engine.Filters, extSet map[string]bool) bool {
	if len(extSet) > 0 && !extSet[strings.ToLower(path.Ext(doc.Path))] {
		return false
	}
	if f.PathScope != "" && !strings.HasPrefix(doc.Path, f.PathScope) {
		return false
	}
	if f.SizeMinBytes > 0 && doc.SizeBytes < f.SizeMinBytes {
		return false
	}
	if f.SizeMaxBytes > 0 && doc.SizeBytes > f.SizeMaxBytes {
		return false
	}
	if !f.ModifiedAfter.IsZero() && !doc.Mtime.After(f.ModifiedAfter) {
		return false
	}
	if !f.ModifiedBefore.IsZero() && !doc.Mtime.Before(f.ModifiedBefore) {
		return false
	}
	return true
}

// extensionSet normalizes the requested suffixes to lowercase, so ".PDF"
// and ".pdf" select the same documents.
func extensionSet(exts []string) map[string]bool {
	if len(exts) == 0 {
		return nil
	}
	set := make(map[string]bool, len(exts))
	for _, ext := range exts {
		set[strings.ToLower(ext)] = true
	}
	return set
}

// underAny reports whether p falls under one of the prefixes.
func underAny(p string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// trimAll drops empty entries and surrounding whitespace.
func trimAll(values []string) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
