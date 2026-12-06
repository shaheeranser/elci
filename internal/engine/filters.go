// Filter compilation: the structured Filters type is the source of truth, and
// an engine grammar is a best-effort accelerator in front of it (01 R13, D13).
// This milestone ships a no-op compiler (plain text passes through unchanged)
// because Kensaku's HTTP /search ignores the filter query parameters we probed
// on the bench (observed 2026-12-06: ext= and modified_after= returned the same
// result as an unfiltered query). Correctness therefore rests on the
// over-fetch + post-filter path, not on the grammar — which is exactly why the
// compiler is a separate, testable seam for when grammar emission lands.

package engine

import (
	"strings"
)

// Query is the compiled engine query: what to send over the wire, before any
// post-filtering. Kept deliberately small so a fresh engine's grammar has a
// narrow target to fill in.
type Query struct {
	// Raw is the accumulator string handed to the engine's text search.
	// With the no-op compiler it is Filters.Text verbatim.
	Raw string
	// Filters is echoed so the caller (and the post-filter) has one value to
	// carry through a search call without re-deriving it.
	Filters Filters
}

// Compiler turns structured filters into an engine query. Implementations must
// be deterministic and must never make correctness depend on the output: the
// orchestrator post-filters the results against the original Filters (D13).
type Compiler interface {
	Compile(f Filters) Query
}

// PassthroughCompiler is the round-1 compiler: it forwards the plain text
// unchanged and leaves every other field to post-filtering. It is the default
// every adapter uses until grammar emission is proven safe.
type PassthroughCompiler struct{}

// Compile returns the text as the raw query, with the filters echoed.
func (PassthroughCompiler) Compile(f Filters) Query {
	return Query{Raw: strings.TrimSpace(f.Text), Filters: f}
}
