// Post-filtering: the orchestrator's structured filters are the source of
// truth, and engine results are checked against them in Elçi (01 R10, D13).
// The engine over-fetches so that an engine which ignores a filter (Kensaku's
// HTTP /search does exactly that for ext and modified_after — observed on the
// bench 2026-12-06) still leaves enough correct results after the drop.

package engine

import (
	"path"
	"strings"
)

// DefaultOverFetchFactor is how many more results the adapter asks the engine
// for than the caller's limit, defaulting to 3× (01 design, OD-05 keeps this
// value provisional until real-corpus latency says otherwise).
const DefaultOverFetchFactor = 3

// OverFetch returns how many results to request from the engine so that after
// post-filtering at least limit survive. A zero limit means the caller wants
// the engine default and no over-fetch is applied (returns 0). A factor below
// 1 is treated as 1.
func OverFetch(limit, factor int) int {
	if limit <= 0 {
		return 0
	}
	if factor < 1 {
		factor = 1
	}
	return limit * factor
}

// PostFilter keeps only the results whose metadata satisfies the structured
// filters, then caps the list at limit (0 = no cap). A result missing the
// metadata a filter needs is kept fail-open and flagged Unfiltered rather than
// silently dropped — dropping on absent data hides a real engine defect behind
// a correct-looking empty result (01 design, "Failure modes"). Text is not
// re-checked: the engine already ranked on it, and this filter is about the
// metadata fields the engine may ignore.
func PostFilter(results []Result, f Filters, limit int) []Result {
	exts := normalizeExtensions(f.Extensions)
	out := make([]Result, 0, len(results))
	for _, r := range results {
		keep, unfiltered := matchesMeta(r, f, exts)
		if !keep {
			continue
		}
		r.Unfiltered = r.Unfiltered || unfiltered
		out = append(out, r)
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

// matchesMeta reports whether one result survives the metadata filters and,
// separately, whether missing metadata forced a fail-open keep.
func matchesMeta(r Result, f Filters, exts map[string]bool) (keep, unfiltered bool) {
	if len(exts) > 0 && !exts[strings.ToLower(path.Ext(r.Path))] {
		return false, false
	}
	if f.PathScope != "" && !strings.HasPrefix(r.Path, f.PathScope) {
		return false, false
	}

	missing := false
	if f.SizeMinBytes > 0 || f.SizeMaxBytes > 0 {
		if r.SizeBytes == 0 {
			missing = true
		} else {
			if f.SizeMinBytes > 0 && r.SizeBytes < f.SizeMinBytes {
				return false, false
			}
			if f.SizeMaxBytes > 0 && r.SizeBytes > f.SizeMaxBytes {
				return false, false
			}
		}
	}
	if !f.ModifiedAfter.IsZero() || !f.ModifiedBefore.IsZero() {
		if r.Mtime.IsZero() {
			missing = true
		} else {
			if !f.ModifiedAfter.IsZero() && !r.Mtime.After(f.ModifiedAfter) {
				return false, false
			}
			if !f.ModifiedBefore.IsZero() && !r.Mtime.Before(f.ModifiedBefore) {
				return false, false
			}
		}
	}
	return true, missing
}

// normalizeExtensions lower-cases the requested suffixes so ".PDF" and ".pdf"
// select the same documents.
func normalizeExtensions(exts []string) map[string]bool {
	if len(exts) == 0 {
		return nil
	}
	set := make(map[string]bool, len(exts))
	for _, e := range exts {
		set[strings.ToLower(e)] = true
	}
	return set
}
