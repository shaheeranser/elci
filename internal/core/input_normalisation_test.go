package core

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
)

func TestPrepareParserInput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  Kind
		input string
		want  string
	}{
		{"curated Roman Urdu", Search, "Pichlay saal ki tasveerain, dikhao",
			"pichle saal ki tasveeren, dikhao\nRoman Urdu search terms: tasveeren = pictures; pichle saal = last year"},
		{"Urdu character variants", Search, "كـتاب اور تصوير", "کتاب اور تصویر"},
		{"English control", Search, "Find Rasheed’s PDF files from  March.", "Find Rasheed’s PDF files from  March."},
		{"file identifier", Search, "Find tasveerain.pdf and x_tasveerain", "Find tasveerain.pdf and x_tasveerain"},
		{"action control", Action, "theme ko dark kar do", "theme ko dark kar do"},
		{"refusal control", Refusal, "pichlay saal ki files delete kar do", "pichlay saal ki files delete kar do"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := PrepareParserInput(tc.kind, tc.input); got != tc.want {
				t.Fatalf("prepared %q; want %q", got, tc.want)
			}
		})
	}
}

func TestInterpreterNormalisesBeforeParsingAndGroundsOutput(t *testing.T) {
	query := "pichhlay saal ki tasweerain dikhao"
	want := "pichle saal ki tasveeren dikhao\nRoman Urdu search terms: tasveeren = pictures; pichle saal = last year"
	parser := parserFunc(func(_ context.Context, kind Kind, input string, _ time.Time) (json.RawMessage, error) {
		if kind != Search || input != want {
			t.Fatalf("parser got %s %q; want search %q", kind, input, want)
		}
		return json.RawMessage(`{"text":"تصاویر"}`), nil
	})
	interpreter, err := NewInterpreter(parser, config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	today := time.Date(2026, time.December, 6, 0, 0, 0, 0, time.UTC)
	got, err := interpreter.Interpret(context.Background(), query, today)
	if err != nil || !strings.Contains(string(got.Parsed), `"modified_before":"2026-01-01"`) ||
		!strings.Contains(string(got.Parsed), `"ext":["jpg","jpeg","png"]`) {
		t.Fatalf("interpretation = %+v, %v", got, err)
	}
}
