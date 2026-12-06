package engine_test

import (
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
)

func TestOverFetch(t *testing.T) {
	tests := []struct {
		name   string
		limit  int
		factor int
		want   int
	}{
		{"default factor triples", 10, engine.DefaultOverFetchFactor, 30},
		{"zero limit stays zero", 0, 3, 0},
		{"factor below one is one", 5, 0, 5},
		{"negative limit stays zero", -1, 3, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := engine.OverFetch(tt.limit, tt.factor); got != tt.want {
				t.Errorf("OverFetch(%d, %d) = %d, want %d", tt.limit, tt.factor, got, tt.want)
			}
		})
	}
}

func TestPostFilterDropsMetadataViolations(t *testing.T) {
	after := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	results := []engine.Result{
		{Path: "/a/keep.pdf", SizeBytes: 2000, Mtime: after.Add(48 * time.Hour)},
		{Path: "/a/wrong-ext.txt", SizeBytes: 2000, Mtime: after.Add(48 * time.Hour)},
		{Path: "/b/out-of-scope.pdf", SizeBytes: 2000, Mtime: after.Add(48 * time.Hour)},
		{Path: "/a/too-small.pdf", SizeBytes: 10, Mtime: after.Add(48 * time.Hour)},
		{Path: "/a/too-old.pdf", SizeBytes: 2000, Mtime: after.Add(-48 * time.Hour)},
	}
	f := engine.Filters{
		Extensions:    []string{".pdf"},
		PathScope:     "/a/",
		SizeMinBytes:  1000,
		ModifiedAfter: after,
	}
	got := engine.PostFilter(results, f, 0)
	if len(got) != 1 || got[0].Path != "/a/keep.pdf" {
		t.Fatalf("PostFilter kept %v, want only /a/keep.pdf", paths(got))
	}
	if got[0].Unfiltered {
		t.Error("Unfiltered = true for a fully-checked result")
	}
}

func TestPostFilterCapsAtLimit(t *testing.T) {
	results := []engine.Result{
		{Path: "/a/1.pdf"}, {Path: "/a/2.pdf"}, {Path: "/a/3.pdf"},
	}
	got := engine.PostFilter(results, engine.Filters{}, 2)
	if len(got) != 2 {
		t.Fatalf("PostFilter with limit 2 returned %d results", len(got))
	}
}

// TestPostFilterFailOpenOnMissingMetadata is the failure-mode the design
// singles out: a result without the metadata a filter needs is kept and
// flagged, never silently dropped.
func TestPostFilterFailOpenOnMissingMetadata(t *testing.T) {
	f := engine.Filters{SizeMinBytes: 1_000_000}
	results := []engine.Result{{Path: "/a/unknown-size.pdf"}} // SizeBytes == 0
	got := engine.PostFilter(results, f, 0)
	if len(got) != 1 {
		t.Fatalf("missing-metadata result was dropped, want fail-open keep")
	}
	if !got[0].Unfiltered {
		t.Error("Unfiltered = false, want true for a result missing its size")
	}
}

func TestPassthroughCompilerForwardsText(t *testing.T) {
	f := engine.Filters{Text: "  exchange semester  ", Extensions: []string{".pdf"}, Limit: 5}
	q := engine.PassthroughCompiler{}.Compile(f)
	if q.Raw != "exchange semester" {
		t.Errorf("Raw = %q, want the trimmed text", q.Raw)
	}
	if len(q.Filters.Extensions) != 1 || q.Filters.Limit != 5 {
		t.Errorf("Compile dropped structured filters: %+v", q.Filters)
	}
}

func paths(rs []engine.Result) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Path
	}
	return out
}
