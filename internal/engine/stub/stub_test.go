// Contract tests for the stub engine, run through the five surfaces only
// (external test package on purpose: if the interfaces cannot express a
// check, the contract is wrong, not the test).
package stub_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
	"github.com/shaheeranser/elci/internal/engine/stub"
)

func newEngine(t *testing.T) *stub.Engine {
	t.Helper()
	e, err := stub.New()
	if err != nil {
		t.Fatalf("stub.New() error = %v", err)
	}
	return e
}

func TestSearchRanksNameMatchAboveContentMatch(t *testing.T) {
	e := newEngine(t)
	resp, err := e.Search(context.Background(), engine.Filters{Text: "invoice"})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	// "invoice" matches one fixture by name and one by content, nothing else.
	if len(resp.Results) != 2 {
		t.Fatalf("Search(invoice) returned %d results, want 2", len(resp.Results))
	}
	top := resp.Results[0]
	if top.Path != "/fixtures/finance/invoice-2026-03.pdf" || top.Score != 2 {
		t.Errorf("top result = %s (score %v), want the name match invoice-2026-03.pdf (score 2)", top.Path, top.Score)
	}
	if resp.Results[1].Path != "/fixtures/finance/bank-statement-q1.pdf" || resp.Results[1].Score != 1 {
		t.Errorf("second result = %s (score %v), want the content match bank-statement-q1.pdf (score 1)", resp.Results[1].Path, resp.Results[1].Score)
	}
}

func TestSearchHonorsFilters(t *testing.T) {
	e := newEngine(t)
	tests := []struct {
		name    string
		filters engine.Filters
		check   func(t *testing.T, resp engine.SearchResponse)
	}{
		{
			name:    "extension filter",
			filters: engine.Filters{Extensions: []string{".pdf"}},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) == 0 {
					t.Fatal("no results for .pdf")
				}
				for _, r := range resp.Results {
					if !strings.HasSuffix(r.Path, ".pdf") {
						t.Errorf("%s passed the .pdf filter", r.Path)
					}
				}
			},
		},
		{
			name:    "path scope filter",
			filters: engine.Filters{PathScope: "/fixtures/finance"},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) == 0 {
					t.Fatal("no results under /fixtures/finance")
				}
				for _, r := range resp.Results {
					if !strings.HasPrefix(r.Path, "/fixtures/finance") {
						t.Errorf("%s escaped the /fixtures/finance scope", r.Path)
					}
				}
			},
		},
		{
			name:    "size minimum filter",
			filters: engine.Filters{SizeMinBytes: 1_000_000},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) == 0 {
					t.Fatal("no results at or above 1 MB")
				}
				for _, r := range resp.Results {
					if r.SizeBytes < 1_000_000 {
						t.Errorf("%s (%d bytes) passed the 1 MB floor", r.Path, r.SizeBytes)
					}
				}
			},
		},
		{
			name:    "size maximum filter",
			filters: engine.Filters{SizeMaxBytes: 50_000},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) == 0 {
					t.Fatal("no results under 50 KB")
				}
				for _, r := range resp.Results {
					if r.SizeBytes > 50_000 {
						t.Errorf("%s (%d bytes) passed the 50 KB ceiling", r.Path, r.SizeBytes)
					}
				}
			},
		},
		{
			name: "modified-after filter",
			filters: engine.Filters{
				ModifiedAfter: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
			},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) == 0 {
					t.Fatal("no results modified after 2026-10-01")
				}
				for _, r := range resp.Results {
					if !r.Mtime.After(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)) {
						t.Errorf("%s (%s) passed the modified-after bound", r.Path, r.Mtime)
					}
				}
			},
		},
		{
			name: "modified-before filter",
			filters: engine.Filters{
				ModifiedBefore: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) == 0 {
					t.Fatal("no results modified before 2026-01-01")
				}
				for _, r := range resp.Results {
					if !r.Mtime.Before(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
						t.Errorf("%s (%s) passed the modified-before bound", r.Path, r.Mtime)
					}
				}
			},
		},
		{
			name:    "limit caps results",
			filters: engine.Filters{Limit: 3},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) != 3 {
					t.Fatalf("got %d results, want the 3-result limit", len(resp.Results))
				}
			},
		},
		{
			name:    "combined text and extension",
			filters: engine.Filters{Text: "invoice", Extensions: []string{".pdf"}},
			check: func(t *testing.T, resp engine.SearchResponse) {
				if len(resp.Results) != 2 {
					t.Fatalf("got %d results, want the 2 pdf invoice matches", len(resp.Results))
				}
				for _, r := range resp.Results {
					if !strings.HasSuffix(r.Path, ".pdf") {
						t.Errorf("%s passed the combined .pdf filter", r.Path)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := e.Search(context.Background(), tt.filters)
			if err != nil {
				t.Fatalf("Search() error = %v", err)
			}
			tt.check(t, resp)
		})
	}
}

func TestSearchUrduTextMatchesCodepointExact(t *testing.T) {
	e := newEngine(t)
	resp, err := e.Search(context.Background(), engine.Filters{Text: "روزنامچہ"})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(resp.Results) != 1 {
		t.Fatalf("got %d results for the Urdu query, want 1", len(resp.Results))
	}
	if got := resp.Results[0].Path; got != "/fixtures/personal/roznamcha-2026.txt" {
		t.Errorf("top result = %s, want the roznamcha fixture", got)
	}
}

func TestSearchWithoutMatchIsEmptyNotError(t *testing.T) {
	e := newEngine(t)
	resp, err := e.Search(context.Background(), engine.Filters{Text: "xyzzy-no-such-term"})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(resp.Results) != 0 {
		t.Fatalf("got %d results, want 0", len(resp.Results))
	}
}

func TestSearchHonorsRootsAndExclusions(t *testing.T) {
	ctx := context.Background()
	e := newEngine(t)

	before, err := e.Search(ctx, engine.Filters{Text: "roznamcha"})
	if err != nil {
		t.Fatalf("Search() before exclusion: %v", err)
	}
	if len(before.Results) != 1 {
		t.Fatalf("got %d results before exclusion, want 1", len(before.Results))
	}

	if err := e.SetRoots(ctx, []string{"/fixtures/personal"}); err != nil {
		t.Fatalf("SetRoots() error = %v", err)
	}
	scoped, err := e.Search(ctx, engine.Filters{})
	if err != nil {
		t.Fatalf("Search() with roots: %v", err)
	}
	if len(scoped.Results) == 0 {
		t.Fatal("no results under the personal root")
	}
	for _, r := range scoped.Results {
		if !strings.HasPrefix(r.Path, "/fixtures/personal") {
			t.Errorf("%s escaped the /fixtures/personal root", r.Path)
		}
	}

	if err := e.SetExclusions(ctx, []string{"/fixtures/personal/roznamcha-2026.txt"}); err != nil {
		t.Fatalf("SetExclusions() error = %v", err)
	}
	excluded, err := e.Search(ctx, engine.Filters{Text: "roznamcha"})
	if err != nil {
		t.Fatalf("Search() after exclusion: %v", err)
	}
	if len(excluded.Results) != 0 {
		t.Errorf("excluded fixture still returned: %v", excluded.Results)
	}
}

func TestSearchCancelledContext(t *testing.T) {
	e := newEngine(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := e.Search(ctx, engine.Filters{}); err == nil {
		t.Fatal("Search() on a cancelled context returned nil error")
	}
}

// TestDeadlineIsTypedTimeout pins the stub's timeout behavior (01 R8): a
// context deadline surfaces as engine.ErrTimeout with the stage named, so the
// same assertion holds for the Kensaku adapter (which routes transport
// timeouts through the same engine.ContextError helper).
func TestDeadlineIsTypedTimeout(t *testing.T) {
	e := newEngine(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()

	// The deadline may or may not have fired by the time Search runs; loop
	// until it has, so the check does not depend on scheduling.
	var err error
	for i := 0; i < 1000; i++ {
		_, err = e.Search(ctx, engine.Filters{})
		if err != nil {
			break
		}
	}
	if !errors.Is(err, engine.ErrTimeout) {
		t.Fatalf("Search() on a fired deadline = %v, want engine.ErrTimeout", err)
	}

	var engErr *engine.Error
	if !errors.As(err, &engErr) {
		t.Fatalf("timeout error %v is not an *engine.Error", err)
	}
	if engErr.Stage != "search" {
		t.Errorf("stage = %q, want search", engErr.Stage)
	}
}

// TestCapabilitiesDriveDegradation documents the contract higher layers use
// (01 R8): OCR is unavailable on the stub, so a caller that needs OCR must
// branch on Capabilities rather than attempt an extraction.
func TestCapabilitiesDriveDegradation(t *testing.T) {
	e := newEngine(t)
	caps, err := e.Capabilities(context.Background())
	if err != nil {
		t.Fatalf("Capabilities() error = %v", err)
	}
	if caps.OCR {
		t.Fatal("stub reports OCR; this test assumes OCR is unavailable")
	}
	// A caller degrading on !OCR must not call into an extraction path; here
	// that means a scan yields no runtime-extracted text, and the stub's
	// Snippet of a scan returns only the recorded fixture content.
	snip, err := e.Snippet(context.Background(), "/fixtures/uni/admission-letter-2025.pdf", stub.MaxSnippetBytes)
	if err != nil {
		t.Fatalf("Snippet() error = %v", err)
	}
	if !strings.Contains(snip.Text, "synthetic programme") {
		t.Errorf("recorded fixture content not returned: %q", snip.Text)
	}
}

func TestSnippetTruncatesToBudget(t *testing.T) {
	e := newEngine(t)
	snip, err := e.Snippet(context.Background(), "/fixtures/finance/invoice-2026-03.pdf", 20)
	if err != nil {
		t.Fatalf("Snippet() error = %v", err)
	}
	if len(snip.Text) != 20 {
		t.Errorf("excerpt length = %d, want 20", len(snip.Text))
	}
	if !snip.Truncated {
		t.Error("Truncated = false, want true for a clipped excerpt")
	}
}

func TestSnippetWholeExcerptWithinBudget(t *testing.T) {
	e := newEngine(t)
	snip, err := e.Snippet(context.Background(), "/fixtures/finance/invoice-2026-03.pdf", stub.MaxSnippetBytes)
	if err != nil {
		t.Fatalf("Snippet() error = %v", err)
	}
	if snip.Truncated {
		t.Error("Truncated = true, want false when the content fits the budget")
	}
}

func TestSnippetUnknownPathIsTypedNotFound(t *testing.T) {
	e := newEngine(t)
	_, err := e.Snippet(context.Background(), "/fixtures/does-not-exist.txt", 128)
	if !errors.Is(err, engine.ErrNotFound) {
		t.Fatalf("Snippet() error = %v, want engine.ErrNotFound", err)
	}

	var engErr *engine.Error
	if !errors.As(err, &engErr) {
		t.Fatalf("Snippet() error %v is not an *engine.Error", err)
	}
	if engErr.Stage != "snippet" {
		t.Errorf("stage = %q, want snippet", engErr.Stage)
	}
	if engErr.Err == nil {
		t.Error("typed error carries no cause")
	}
}

func TestSnippetOverBudgetIsTypedOverBudget(t *testing.T) {
	e := newEngine(t)
	_, err := e.Snippet(context.Background(), "/fixtures/finance/invoice-2026-03.pdf", stub.MaxSnippetBytes+1)
	if !errors.Is(err, engine.ErrOverBudget) {
		t.Fatalf("Snippet() error = %v, want engine.ErrOverBudget", err)
	}
}

func TestStateReportsFreshnessAndModel(t *testing.T) {
	e := newEngine(t)
	state, err := e.State(context.Background())
	if err != nil {
		t.Fatalf("State() error = %v", err)
	}
	wantAsOf := time.Date(2026, 11, 28, 21, 45, 0, 0, time.UTC)
	if !state.AsOf.Equal(wantAsOf) {
		t.Errorf("AsOf = %s, want the newest fixture mtime %s", state.AsOf, wantAsOf)
	}
	if !state.WatcherHealthy {
		t.Error("WatcherHealthy = false, want true")
	}
	if !strings.Contains(state.Model, "stub-engine") || !strings.Contains(state.Model, "iface-v") {
		t.Errorf("Model = %q, want it to name the stub and its interface version", state.Model)
	}
}

func TestLifecycleRescanReportsProgress(t *testing.T) {
	ctx := context.Background()
	e := newEngine(t)

	before, err := e.Progress(ctx)
	if err != nil {
		t.Fatalf("Progress() error = %v", err)
	}
	if before.Running || before.Done != 0 || before.Total != 0 {
		t.Errorf("initial progress = %+v, want all zeros", before)
	}

	if err := e.Rescan(ctx); err != nil {
		t.Fatalf("Rescan() error = %v", err)
	}
	after, err := e.Progress(ctx)
	if err != nil {
		t.Fatalf("Progress() error = %v", err)
	}
	if after.Running {
		t.Error("Rescan() left Running = true, want the instant rescan to be done")
	}
	if after.Done != after.Total || after.Total == 0 {
		t.Errorf("progress after rescan = %+v, want Done == Total > 0", after)
	}
}

func TestSetRootsRejectsEmptyList(t *testing.T) {
	e := newEngine(t)
	if err := e.SetRoots(context.Background(), []string{"", "  "}); err == nil {
		t.Fatal("SetRoots() with only blanks returned nil error")
	}
}

func TestCapabilitiesAreHonest(t *testing.T) {
	e := newEngine(t)
	caps, err := e.Capabilities(context.Background())
	if err != nil {
		t.Fatalf("Capabilities() error = %v", err)
	}
	if caps.OCR {
		t.Error("OCR = true; the stub cannot extract text at runtime")
	}
	if !caps.DateFilters || !caps.SizeFilters {
		t.Errorf("date/size filters = %v/%v, want true (the stub honours them exactly)", caps.DateFilters, caps.SizeFilters)
	}
	if !strings.Contains(strings.Join(caps.Scripts, ","), "arabic") {
		t.Errorf("Scripts = %v, want it to include arabic (Urdu)", caps.Scripts)
	}
}
