package core

import (
	"regexp"
	"strings"
)

var urduCharacters = strings.NewReplacer("ك", "ک", "ي", "ی", "ـ", "")
var searchToken = regexp.MustCompile(`[\p{L}\p{M}\p{N}_.-]+`)

// PrepareParserInput exposes the runtime search rules to the offline eval
// harness. Non-search routes preserve the original input.
func PrepareParserInput(kind Kind, input string) string {
	if kind != Search {
		return input
	}
	canonical, glossary := prepareSearchInput(input)
	return canonical + glossary
}

func prepareSearchInput(input string) (string, string) {
	canonical := canonicalSearchInput(input)
	tokens := searchToken.FindAllString(strings.ToLower(canonical), -1)
	for index, token := range tokens {
		tokens[index] = strings.Trim(token, ".")
	}
	query := " " + strings.Join(tokens, " ") + " "
	var hints []string
	for _, term := range []struct{ roman, english string }{
		{"tasveeren", "pictures"},
		{"tasveer", "picture"},
		{"pichle saal", "last year"},
		{"pichle mahine", "last month"},
		{"pichle hafte", "last week"},
	} {
		if strings.Contains(query, " "+term.roman+" ") {
			hints = append(hints, term.roman+" = "+term.english)
		}
	}
	if len(hints) == 0 {
		return canonical, ""
	}
	return canonical, "\nRoman Urdu search terms: " + strings.Join(hints, "; ")
}

func canonicalSearchInput(input string) string {
	return searchToken.ReplaceAllStringFunc(urduCharacters.Replace(input), func(token string) string {
		word := strings.Trim(token, ".")
		var canonical string
		switch strings.ToLower(word) {
		case "tasveerain", "tasweerain", "tasweeren":
			canonical = "tasveeren"
		case "pichlay", "pichhlay", "pichhle":
			canonical = "pichle"
		case "mahinay":
			canonical = "mahine"
		case "haftay":
			canonical = "hafte"
		default:
			return token
		}
		return strings.Replace(token, word, canonical, 1)
	})
}
