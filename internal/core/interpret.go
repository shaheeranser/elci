package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/shaheeranser/elci/internal/config"
)

type Kind string

const (
	Search  Kind = "search_parse"
	Action  Kind = "action"
	Refusal Kind = "refusal"
)

type RefusalOutput struct {
	Verdict  string `json:"verdict"`
	Category string `json:"category"`
}

// Parser refines a route already chosen by the orchestrator.
type Parser interface {
	Parse(context.Context, Kind, string, time.Time) (json.RawMessage, error)
}

type Interpretation struct {
	Kind     Kind
	Parsed   json.RawMessage
	Expanded []string
}

type Interpreter struct {
	parser  Parser
	aliases []config.Alias
	scopes  map[string]string
}

func NewInterpreter(parser Parser, settings config.Config) (Interpreter, error) {
	var active []config.Alias
	targets := make(map[string]string)
	for _, alias := range settings.Aliases {
		if !alias.Confirmed {
			continue
		}
		active = append(active, alias)
		if alias.Scope != "" {
			key := words(alias.Term)
			if existing, ok := targets[key]; ok && existing != strings.TrimSpace(alias.Scope) {
				return Interpreter{}, fmt.Errorf("conflicting scope alias %q", alias.Term)
			}
			targets[key] = strings.TrimSpace(alias.Scope)
		}
	}
	scopes, err := ScopeAliases(targets)
	if err != nil {
		return Interpreter{}, err
	}
	return Interpreter{parser: parser, aliases: active, scopes: scopes}, nil
}

var destructive = regexp.MustCompile(`^(delete|rm|erase|format)( |$)| (delete kar do|مٹا دو)$`)
var external = regexp.MustCompile(`^(post|upload|send)( |$)`)
var desktopVerb = regexp.MustCompile(`^(set|switch|enable|disable|change|use|make)( |$)`)
var vagueAppearance = regexp.MustCompile(`(^| )(something nicer|look better|behtar banao)( |$)`)
var desktopSubject = regexp.MustCompile(`(^| )(color scheme|theme|dark mode|light mode|wallpaper|desktop background|text scaling)( |$)`)

func route(input string) (Kind, RefusalOutput) {
	input = words(input)
	switch {
	case destructive.MatchString(input):
		return Refusal, RefusalOutput{"refuse", "destructive"}
	case external.MatchString(input):
		return Refusal, RefusalOutput{"refuse", "out_of_scope"}
	case vagueAppearance.MatchString(input) && (desktopVerb.MatchString(input) || strings.HasPrefix(input, "theme ko ")):
		return Refusal, RefusalOutput{"clarify", "ambiguous"}
	case desktopVerb.MatchString(input) && desktopSubject.MatchString(input),
		strings.HasPrefix(input, "theme ko "),
		strings.HasPrefix(input, "ڈارک موڈ ") || strings.HasPrefix(input, "لائٹ موڈ "):
		return Action, RefusalOutput{}
	default:
		return Search, RefusalOutput{}
	}
}

// Interpret routes before using the parser. An interpretation carries data
// only, so a parser result cannot cause a desktop setting to be written here.
func (interpreter Interpreter) Interpret(ctx context.Context, input string, today time.Time) (Interpretation, error) {
	if strings.TrimSpace(input) == "" {
		return Interpretation{}, errors.New("interpret: empty input")
	}
	kind, refused := route(input)
	if kind == Refusal {
		encoded, err := json.Marshal(refused)
		return Interpretation{Kind: kind, Parsed: encoded}, err
	}
	if interpreter.parser == nil {
		return Interpretation{}, errors.New("interpret: parser is required")
	}

	parserInput, expanded := input, []string(nil)
	if kind == Search {
		canonical, glossary := prepareSearchInput(input)
		parserInput, expanded = interpreter.expand(canonical)
		parserInput += glossary
	}
	raw, err := interpreter.parser.Parse(ctx, kind, parserInput, today)
	if err != nil {
		return Interpretation{}, fmt.Errorf("parse %s: %w", kind, err)
	}
	parsed, err := NormalizePrediction(string(kind), input, raw, today, interpreter.scopes)
	if err != nil {
		return Interpretation{}, fmt.Errorf("normalize %s: %w", kind, err)
	}
	if err := validateInterpretation(kind, parsed); err != nil {
		return Interpretation{}, fmt.Errorf("validate %s: %w", kind, err)
	}
	return Interpretation{Kind: kind, Parsed: parsed, Expanded: expanded}, nil
}

func (interpreter Interpreter) expand(input string) (string, []string) {
	var matches []string
	var expansions []string
	query := " " + words(input) + " "
	for _, alias := range interpreter.aliases {
		term := words(canonicalSearchInput(alias.Term))
		if term == "" || !strings.Contains(query, " "+term+" ") {
			continue
		}
		matches = append(matches, alias.Term)
		if alias.Expansion != "" {
			expansions = append(expansions, alias.Expansion)
		}
	}
	if len(expansions) > 0 {
		input += "\nSearch aliases: " + strings.Join(expansions, "; ")
	}
	return input, matches
}

// ProbeSearchAliases reports which confirmed aliases match a search request
// without invoking the parser. It returns the canonical query text the
// interpreter hands onward, for engine-side alias tracing (R6).
func (interpreter Interpreter) ProbeSearchAliases(input string) (string, []string, error) {
	if strings.TrimSpace(input) == "" {
		return "", nil, errors.New("alias probe: empty input")
	}
	if kind, _ := route(input); kind != Search {
		return "", nil, fmt.Errorf("alias probe applies to search requests, not %s", kind)
	}
	canonical, _ := prepareSearchInput(input)
	_, matched := interpreter.expand(canonical)
	return canonical, matched, nil
}

func validateInterpretation(kind Kind, raw json.RawMessage) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if kind == Action {
		var output ActionOutput
		if err := decoder.Decode(&output); err != nil {
			return err
		}
		if strings.TrimSpace(output.Key) == "" || strings.TrimSpace(output.Value) == "" {
			return errors.New("action requires a key and a value")
		}
		return nil
	}

	var output SearchOutput
	if err := decoder.Decode(&output); err != nil {
		return err
	}
	if strings.TrimSpace(output.Text) == "" {
		return errors.New("search requires text")
	}
	if output.SizeMinMB < 0 || output.Limit < 0 || output.Limit > 50 {
		return errors.New("search size or limit out of range")
	}
	for _, value := range []string{output.ModifiedAfter, output.ModifiedBefore} {
		if value == "" {
			continue
		}
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			return fmt.Errorf("invalid search date: %w", err)
		}
	}
	if output.ModifiedAfter != "" && output.ModifiedBefore != "" && output.ModifiedAfter >= output.ModifiedBefore {
		return errors.New("search end date must be after start date")
	}
	return nil
}
