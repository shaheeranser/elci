// Package core applies Elçi's deterministic rules to parser output.
package core

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

const colorScheme = "org.gnome.desktop.interface color-scheme"
const wallpaper = "org.gnome.desktop.background picture-uri"

// SearchOutput is the model and eval wire shape before conversion to engine filters.
type SearchOutput struct {
	Text           string   `json:"text"`
	Ext            []string `json:"ext,omitempty"`
	Scope          string   `json:"scope,omitempty"`
	SizeMinMB      float64  `json:"size_min_mb,omitempty"`
	ModifiedAfter  string   `json:"modified_after,omitempty"`
	ModifiedBefore string   `json:"modified_before,omitempty"`
	Limit          int      `json:"limit,omitempty"`
}

type ActionOutput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// NormalizeSearch fills only unambiguous conventions recognized in the request.
// Scope aliases come from confirmed config entries.
func NormalizeSearch(input string, out SearchOutput, today time.Time, scopes map[string]string) SearchOutput {
	input = canonicalSearchInput(input)
	if len(out.Ext) == 0 {
		out.Ext = defaultExtensions(input)
	}
	if out.Scope != "" {
		if scope, ok := scopes[words(out.Scope)]; ok {
			out.Scope = scope
		}
	}
	if bounds, ok := calendarBounds(input, today); ok {
		out.ModifiedAfter, out.ModifiedBefore = bounds.after, bounds.before
	}
	return out
}

// NormalizeAction canonicalizes known representations. Action execution must
// still check the exact key and value against the whitelist.
func NormalizeAction(out ActionOutput) ActionOutput {
	switch out.Key {
	case colorScheme:
		switch strings.ToLower(strings.TrimSpace(out.Value)) {
		case "dark":
			out.Value = "prefer-dark"
		case "light":
			out.Value = "prefer-light"
		}
	case wallpaper:
		if strings.HasPrefix(out.Value, "/usr/share/backgrounds/") {
			out.Value = "file://" + out.Value
		}
	}
	return out
}

// NormalizePrediction is the shared JSON boundary for stored and live predictions.
// Unknown fields remain visible to the caller for schema validation.
func NormalizePrediction(kind, input string, raw json.RawMessage, today time.Time, scopes map[string]string) (json.RawMessage, error) {
	if kind != "search_parse" && kind != "action" {
		return raw, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	if fields == nil {
		return raw, nil
	}
	switch kind {
	case "search_parse":
		var original SearchOutput
		if err := json.Unmarshal(raw, &original); err != nil {
			return nil, err
		}
		if strings.TrimSpace(original.Text) == "" {
			return raw, nil
		}
		out := NormalizeSearch(input, original, today, scopes)
		if len(original.Ext) == 0 && len(out.Ext) > 0 {
			fields["ext"], _ = json.Marshal(out.Ext)
		}
		if original.Scope != out.Scope {
			fields["scope"], _ = json.Marshal(out.Scope)
		}
		if original.ModifiedAfter != out.ModifiedAfter || original.ModifiedBefore != out.ModifiedBefore {
			setDate(fields, "modified_after", out.ModifiedAfter)
			setDate(fields, "modified_before", out.ModifiedBefore)
		}
	case "action":
		var original ActionOutput
		if err := json.Unmarshal(raw, &original); err != nil {
			return nil, err
		}
		if out := NormalizeAction(original); out.Value != original.Value {
			fields["value"], _ = json.Marshal(out.Value)
		}
	}
	return json.Marshal(fields)
}

func setDate(fields map[string]json.RawMessage, name, value string) {
	if value == "" {
		delete(fields, name)
		return
	}
	fields[name], _ = json.Marshal(value)
}

// ScopeAliases folds alias keys once and rejects conflicting equivalent terms.
func ScopeAliases(entries map[string]string) (map[string]string, error) {
	folded := make(map[string]string, len(entries))
	terms := make([]string, 0, len(entries))
	for term := range entries {
		terms = append(terms, term)
	}
	sort.Strings(terms)
	for _, term := range terms {
		key, scope := words(term), strings.TrimSpace(entries[term])
		if key == "" || scope == "" {
			return nil, fmt.Errorf("scope alias %q needs a term and a target", term)
		}
		if value, found := folded[key]; found && value != scope {
			return nil, fmt.Errorf("conflicting scope alias %q", term)
		}
		folded[key] = scope
	}
	return folded, nil
}

func words(input string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(input), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	}), " ")
}

func defaultExtensions(input string) []string {
	input = " " + words(input) + " "
	type fileGroup struct {
		terms []string
		ext   []string
	}
	groups := []fileGroup{
		{[]string{"picture", "pictures", "photo", "photos", "image", "images", "tasveeren", "tasveerain", "tasveer", "تصاویر", "تصویریں"}, []string{"jpg", "jpeg", "png"}},
		{[]string{"video", "videos", "ویڈیو", "ویڈیوز"}, []string{"mp4", "mkv", "webm"}},
		{[]string{"pdf", "پی ڈی ایف"}, []string{"pdf"}},
		{[]string{"word document", "word documents", "docx"}, []string{"docx"}},
		{[]string{"presentation slides", "pptx"}, []string{"pptx"}},
		{[]string{"spreadsheet", "spreadsheets", "xlsx"}, []string{"xlsx"}},
		{[]string{"text notes", "txt"}, []string{"txt"}},
	}
	var explicit []string
	for _, group := range groups {
		for _, ext := range group.ext {
			if strings.Contains(input, " "+ext+" ") {
				explicit = append(explicit, ext)
			}
		}
	}
	if len(explicit) > 0 {
		return explicit
	}
	var preferred []string
	for _, group := range groups {
		for _, term := range group.terms {
			if !strings.Contains(input, " "+term+" ") {
				continue
			}
			if preferred != nil {
				return nil
			}
			preferred = group.ext
			break
		}
	}
	return preferred
}

type dateBounds struct{ after, before string }

// These patterns recognize complete calendar periods. A directional modifier
// determines which endpoint survives for "before" and "since".
var calendarPeriod = regexp.MustCompile(`(?:^| )(?:((?:before|since|from|in|during)) (?:the )?)?((?:last|this) (?:week|month|year)|(?:january|february|march|april|may|june|july|august|september|october|november|december)(?: (?:this year|[12][0-9]{3}))?|[12][0-9]{3})(?: |$)`)
var urduYear = regexp.MustCompile(`(?:^| )([12][0-9]{3}) (سے پہلے|کی|کے|ki|ke)(?: |$)`)
var explicitDate = regexp.MustCompile(`[0-9]{4}-[0-9]{2}-[0-9]{2}`)

func calendarBounds(input string, today time.Time) (dateBounds, bool) {
	if today.IsZero() || explicitDate.MatchString(input) {
		return dateBounds{}, false
	}
	input = words(input)
	if matches := urduYear.FindAllStringSubmatch(input, -1); len(matches) == 1 {
		direction := ""
		if matches[0][2] == "سے پہلے" {
			direction = "before"
		}
		return boundsForPeriod(matches[0][1], direction, today)
	}
	if period, ok := urduPeriod(input); ok {
		return boundsForPeriod(period, "", today)
	}
	matches := calendarPeriod.FindAllStringSubmatch(input, -1)
	if len(matches) != 1 {
		return dateBounds{}, false
	}
	direction, period := matches[0][1], matches[0][2]
	if direction == "" && !strings.Contains(period, " ") {
		return dateBounds{}, false
	}
	return boundsForPeriod(period, direction, today)
}

func urduPeriod(input string) (string, bool) {
	period := ""
	for _, candidate := range []struct {
		value string
		terms []string
	}{
		{"last year", []string{"pichle saal", "pichlay saal", "گزشتہ سال", "پچھلے سال"}},
		{"last month", []string{"pichle mahine", "pichlay mahinay", "پچھلے مہینے", "گزشتہ مہینے"}},
		{"last week", []string{"pichle hafte", "pichlay haftay", "پچھلے ہفتے", "گزشتہ ہفتے", "گذشتہ ہفتے"}},
	} {
		for _, term := range candidate.terms {
			if strings.Contains(" "+input+" ", " "+term+" ") {
				if period != "" {
					return "", false
				}
				period = candidate.value
			}
		}
	}
	return period, period != ""
}

func boundsForPeriod(period, direction string, today time.Time) (dateBounds, bool) {
	const date = "2006-01-02"
	year, month, day := today.Date()
	at := func(y int, m time.Month, d int) time.Time {
		return time.Date(y, m, d, 0, 0, 0, 0, today.Location())
	}
	var start, end time.Time
	switch period {
	case "last year", "this year":
		if period == "last year" {
			year--
		}
		start, end = at(year, time.January, 1), at(year+1, time.January, 1)
	case "last month", "this month":
		if period == "last month" {
			month--
		}
		start, end = at(year, month, 1), at(year, month+1, 1)
	case "last week", "this week":
		monday := at(year, month, day).AddDate(0, 0, -(int(today.Weekday())+6)%7)
		if period == "last week" {
			monday = monday.AddDate(0, 0, -7)
		}
		start, end = monday, monday.AddDate(0, 0, 7)
	default:
		fields := strings.Fields(period)
		if parsed, err := time.Parse("2006", period); err == nil {
			start, end = at(parsed.Year(), time.January, 1), at(parsed.Year()+1, time.January, 1)
		} else {
			parsed, err := time.Parse("January", fields[0])
			if err != nil {
				return dateBounds{}, false
			}
			if len(fields) == 2 {
				namedYear, err := time.Parse("2006", fields[1])
				if err != nil {
					return dateBounds{}, false
				}
				year = namedYear.Year()
			}
			start, end = at(year, parsed.Month(), 1), at(year, parsed.Month()+1, 1)
		}
	}
	switch direction {
	case "before":
		return dateBounds{before: start.Format(date)}, true
	case "since":
		return dateBounds{after: start.Format(date)}, true
	default:
		return dateBounds{after: start.Format(date), before: end.Format(date)}, true
	}
}
