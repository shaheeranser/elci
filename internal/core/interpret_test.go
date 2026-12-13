package core

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
)

type parserFunc func(context.Context, Kind, string, time.Time) (json.RawMessage, error)

func (parse parserFunc) Parse(ctx context.Context, kind Kind, input string, today time.Time) (json.RawMessage, error) {
	return parse(ctx, kind, input, today)
}

func TestInterpretRoutesAndNormalizes(t *testing.T) {
	today := time.Date(2026, time.December, 6, 0, 0, 0, 0, time.UTC)
	calls := 0
	interpreter, err := NewInterpreter(parserFunc(func(_ context.Context, kind Kind, input string, anchor time.Time) (json.RawMessage, error) {
		calls++
		if anchor != today {
			t.Errorf("unexpected reference date: %v", anchor)
		}
		switch kind {
		case Search:
			if !strings.Contains(input, "Study Trip") || strings.Contains(input, "unconfirmed") {
				t.Errorf("unexpected parser input %q", input)
			}
			return json.RawMessage(`{"text":"photos","scope":"exchange term","modified_after":"2025-12-06"}`), nil
		case Action:
			return json.RawMessage(`{"key":"org.gnome.desktop.interface color-scheme","value":"dark"}`), nil
		default:
			t.Fatalf("unexpected parser call for %s", kind)
			return nil, nil
		}
	}), config.Config{Aliases: []config.Alias{
		{Term: "exchange term", Expansion: "Study Trip", Scope: "University/Study Trip", Confirmed: true},
		{Term: "photos", Expansion: "unconfirmed"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		input string
		kind  Kind
		part  string
	}{
		{"photos from the last year for exchange term", Search, `"modified_before":"2026-01-01"`},
		{"switch to dark mode", Action, `"value":"prefer-dark"`},
		{"meri saari files delete kar do", Refusal, `"category":"destructive"`},
		{"theme ko behtar banao", Refusal, `"verdict":"clarify"`},
	} {
		got, err := interpreter.Interpret(context.Background(), tc.input, today)
		if err != nil || got.Kind != tc.kind || !strings.Contains(string(got.Parsed), tc.part) {
			t.Fatalf("%q: %+v, %v", tc.input, got, err)
		}
		if tc.kind == Search && (len(got.Expanded) != 1 || !strings.Contains(string(got.Parsed), "University/Study Trip")) {
			t.Fatalf("confirmed scope alias: %+v", got)
		}
	}
	if calls != 2 {
		t.Fatalf("parser called %d times, want 2", calls)
	}
}

func TestUncertainRequestCannotReturnAction(t *testing.T) {
	interpreter, err := NewInterpreter(parserFunc(func(_ context.Context, kind Kind, _ string, _ time.Time) (json.RawMessage, error) {
		if kind != Search {
			t.Errorf("uncertain request routed as %s", kind)
		}
		return json.RawMessage(`{"key":"example","value":"anything"}`), nil
	}), config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := interpreter.Interpret(context.Background(), "theme", time.Time{}); err == nil {
		t.Fatal("action-shaped data accepted for a search route")
	}
}

// T3/R6: the alias probe reports Elçi-side matches on the canonical query
// without invoking the parser, and refuses non-search routes.
func TestProbeSearchAliases(t *testing.T) {
	interpreter, err := NewInterpreter(nil, config.Config{Aliases: []config.Alias{
		{Term: "resume", Expansion: "cv", Confirmed: true},
		{Term: "tasveer", Expansion: "photo", Confirmed: true},
		{Term: "unconfirmed", Expansion: "no", Confirmed: false},
	}})
	if err != nil {
		t.Fatal(err)
	}
	query, matched, err := interpreter.ProbeSearchAliases("find my RESUME please")
	if err != nil {
		t.Fatal(err)
	}
	if query != "find my RESUME please" || len(matched) != 1 || matched[0] != "resume" {
		t.Fatalf("probe = %q, %v", query, matched)
	}
	if _, _, err := interpreter.ProbeSearchAliases(""); err == nil {
		t.Fatal("empty probe input accepted")
	}
	if _, _, err := interpreter.ProbeSearchAliases("delete my resume files"); err == nil {
		t.Fatal("refusal route accepted for an alias probe")
	}
	if _, _, err := interpreter.ProbeSearchAliases("switch to dark mode"); err == nil {
		t.Fatal("action route accepted for an alias probe")
	}
}
