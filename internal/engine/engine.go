// Package engine defines the versioned contract between Elçi and any search
// engine: the five surfaces (search, snippet, state, lifecycle, capabilities)
// every adapter must honour, whatever backs it. Elçi stays replaceable around
// the edges only because every engine interaction goes through these types
// (specs/architecture.md §3).
package engine

import (
	"context"
	"errors"
	"time"
)

// InterfaceVersion versions the five-surface call set as a whole. It moves
// only when a surface's semantics change incompatibly; engines report it
// through State so a supervisor can refuse a mismatched engine (01 R5).
const InterfaceVersion = 1

// Failure classes. Adapters wrap one of these with the failing stage via
// NewError so errors.Is keeps working across the boundary whatever the
// transport (01 design: 401 → ErrAuthFailed, 503 → ErrUnreachable while
// loading, timeout → ErrTimeout).
var (
	ErrUnreachable = errors.New("engine unreachable")
	ErrTimeout     = errors.New("engine timeout")
	ErrNotFound    = errors.New("engine: not found")
	ErrOverBudget  = errors.New("engine: over budget")
	ErrAuthFailed  = errors.New("engine: auth failed")

	// ErrUnsupported marks a surface this engine does not implement in this
	// interface version; adapters use it for typed-unsupported stubs until
	// the sidecar spike proves the daemon's method set (01 design).
	ErrUnsupported = errors.New("engine: unsupported surface")
)

// Error is the error every surface returns: a failure class, the stage that
// failed, and the underlying cause. Unwrap reports the class and the cause
// together so errors.Is(err, engine.ErrTimeout) and errors.Is(err, cause)
// both work across the boundary.
type Error struct {
	Kind  error
	Stage string
	Err   error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Stage + ": " + e.Kind.Error()
	}
	return e.Stage + ": " + e.Kind.Error() + ": " + e.Err.Error()
}

// Unwrap reports both the failure class and the cause; Go's multi-error
// unwrap keeps errors.Is honest for either.
func (e *Error) Unwrap() []error {
	if e.Err == nil {
		return []error{e.Kind}
	}
	return []error{e.Kind, e.Err}
}

// NewError wraps a failure class with the stage name and the cause.
func NewError(stage string, kind error, cause error) *Error {
	return &Error{Kind: kind, Stage: stage, Err: cause}
}

// Filters is the structured query the orchestrator compiles from a
// natural-language request. Engines honour it exactly where they can; where
// their grammar cannot express a field, the orchestrator post-filters
// against the returned metadata (01 R2, D13). A zero field means "no
// constraint".
//
// Units here are bytes and RFC 3339 times; the eval task set's wire format
// uses MB-sized fields (size_min_mb) and the adapter/compiler layer does
// the conversion, so one filter shape serves parser tests and engines alike.
type Filters struct {
	// Text is the free-text term, matched against document name and
	// content. Urdu (Arabic script) is compared codepoint-exact; Latin
	// text is case-folded.
	Text string `json:"text"`
	// Extensions restricts results to these path suffixes,
	// e.g. [".pdf", ".png"].
	Extensions []string `json:"extensions"`
	// PathScope restricts results to paths under this directory prefix.
	PathScope string `json:"path_scope"`
	// SizeMinBytes and SizeMaxBytes bound result size; zero means
	// unbounded on that side.
	SizeMinBytes int64 `json:"size_min_bytes"`
	SizeMaxBytes int64 `json:"size_max_bytes"`
	// ModifiedAfter and ModifiedBefore bound result age; the zero time
	// means unbounded on that side.
	ModifiedAfter  time.Time `json:"modified_after"`
	ModifiedBefore time.Time `json:"modified_before"`
	// Limit caps the number of results; zero selects the engine default.
	Limit int `json:"limit"`
}

// Kind classifies a result for display and post-filtering. The taxonomy is
// deliberately coarse: the orchestrator post-filters, it does not catalogue.
type Kind string

const (
	KindText        Kind = "text"
	KindPDF         Kind = "pdf"
	KindSpreadsheet Kind = "spreadsheet"
)

// Result is one ranked hit. The metadata fields are what the orchestrator
// post-filters against, so they must be present for every result the engine
// claims matches. Unfiltered marks a result that arrived without checkable
// metadata — kept (fail-open) and flagged, never silently dropped (01
// design).
type Result struct {
	Path       string    `json:"path"`
	Kind       Kind      `json:"kind"`
	SizeBytes  int64     `json:"size_bytes"`
	Mtime      time.Time `json:"mtime"`
	Score      float64   `json:"score"`
	Unfiltered bool      `json:"unfiltered,omitempty"`
}

// SearchResponse carries ranked results plus the bookkeeping the orchestrator
// needs to audit the search path; fields grow with the adapter work in 01
// without breaking the surface.
type SearchResponse struct {
	Results []Result `json:"results"`
}

// Searcher is the search surface: structured filters in, ranked results out.
type Searcher interface {
	Search(ctx context.Context, f Filters) (SearchResponse, error)
}

// Snippet is one bounded excerpt of a document.
type Snippet struct {
	Path      string `json:"path"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

// Snippeter is the snippet surface. The budget is in bytes so it stays
// engine-agnostic; tokenization is each engine's own business.
type Snippeter interface {
	Snippet(ctx context.Context, path string, budgetBytes int) (Snippet, error)
}

// State is the engine's self-reported health: index freshness, whether the
// file watcher is healthy, and the engine's own model identifier (01 R4).
type State struct {
	AsOf           time.Time `json:"as_of"`
	WatcherHealthy bool      `json:"watcher_healthy"`
	Model          string    `json:"model"`
}

// StateReader is the state surface a supervisor polls on demand.
type StateReader interface {
	State(ctx context.Context) (State, error)
}

// Progress reports an in-flight or just-finished rescan.
type Progress struct {
	Running bool `json:"running"`
	Done    int  `json:"done"`
	Total   int  `json:"total"`
}

// LifecycleManager is the supervision surface: roots, rescans, progress,
// exclusions. The call set is versioned as a whole through
// InterfaceVersion (01 R5).
type LifecycleManager interface {
	SetRoots(ctx context.Context, roots []string) error
	Rescan(ctx context.Context) error
	Progress(ctx context.Context) (Progress, error)
	SetExclusions(ctx context.Context, prefixes []string) error
}

// Capabilities is what this engine can actually do, so higher layers
// degrade gracefully instead of guessing (01 R6, D13).
type Capabilities struct {
	OCR         bool `json:"ocr"`
	DateFilters bool `json:"date_filters"`
	SizeFilters bool `json:"size_filters"`
	// Scripts lists the writing systems the engine indexes,
	// e.g. "latin", "arabic" (Urdu).
	Scripts []string `json:"scripts"`
}

// CapabilityLister is the capabilities surface.
type CapabilityLister interface {
	Capabilities(ctx context.Context) (Capabilities, error)
}
