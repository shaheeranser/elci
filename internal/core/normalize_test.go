package core

import (
	"encoding/json"
	"slices"
	"testing"
	"time"
)

func TestNormalizeSearch(t *testing.T) {
	today := time.Date(2026, time.December, 6, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		input  string
		after  string
		before string
		ext    []string
	}{
		{"photos from the last year", "2025-01-01", "2026-01-01", []string{"jpg", "jpeg", "png"}},
		{"video from March this year", "2026-03-01", "2026-04-01", []string{"mp4", "mkv", "webm"}},
		{"invoices from before January 2025", "", "2025-01-01", nil},
		{"notes since July 2024", "2024-07-01", "", nil},
		{"word documents from last month", "2026-11-01", "2026-12-01", []string{"docx"}},
		{"مارچ کی تصویریں", "", "", []string{"jpg", "jpeg", "png"}},
		{"گذشتہ ہفتے کی تصویریں", "2026-11-23", "2026-11-30", []string{"jpg", "jpeg", "png"}},
		{"حکومت کی فائلیں 2023 سے پہلے", "", "2023-01-01", nil},
		{"pichle saal ki tasveeren", "2025-01-01", "2026-01-01", []string{"jpg", "jpeg", "png"}},
		{"2024 ki tasveeren", "2024-01-01", "2025-01-01", []string{"jpg", "jpeg", "png"}},
		{"photos and videos", "", "", nil},
		{"find mp4 videos", "", "", []string{"mp4"}},
		{"notes about model 2024", "", "", nil},
		{"files from 2024-03-05 to 2024-03-07", "", "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			out := NormalizeSearch(tc.input, SearchOutput{Text: "sample"}, today, nil)
			if out.ModifiedAfter != tc.after || out.ModifiedBefore != tc.before || !slices.Equal(out.Ext, tc.ext) {
				t.Fatalf("got %+v; want bounds %q to %q, ext %v", out, tc.after, tc.before, tc.ext)
			}
		})
	}
}

func TestNormalizePrediction(t *testing.T) {
	scopes, err := ScopeAliases(map[string]string{"Study Trip": "University/Study Trip"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := NormalizePrediction("search_parse", "photos from this year", json.RawMessage(
		`{"text":"photos","scope":"study trip","ext":["webp"],"unknown":true}`),
		time.Date(2024, time.February, 29, 0, 0, 0, 0, time.UTC), scopes)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"ext":["webp"],"modified_after":"2024-01-01","modified_before":"2025-01-01","scope":"University/Study Trip","text":"photos","unknown":true}`
	if string(raw) != want {
		t.Fatalf("got %s; want %s", raw, want)
	}
}

func TestNormalizeAction(t *testing.T) {
	out := NormalizeAction(ActionOutput{Key: colorScheme, Value: "dark"})
	if out.Value != "prefer-dark" {
		t.Fatalf("color scheme: got %q", out.Value)
	}
	out = NormalizeAction(ActionOutput{Key: "some other key", Value: "dark"})
	if out.Value != "dark" {
		t.Fatalf("unexpected change on unrecognized key: %q", out.Value)
	}
}
