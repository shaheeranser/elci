// Contract test: the marshalled Go wire types must agree with the committed
// JSON schema (01 R1, T2). This is a key-set and top-level type check, not a
// full JSON Schema validator — stdlib only (specs/architecture.md §7) — but
// it fails the moment a json tag is renamed or a field's type flips, which is
// the drift that matters between the struct and the published schema.
package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/engine"
)

// schemaPath is relative to this package (internal/engine) at test time.
var schemaPath = filepath.Join("..", "..", "specs", "01-engine-interface", "schema", "engine.schema.json")

type schemaProp struct {
	Type   string `json:"type"`
	Format string `json:"format"`
}

type schemaDef struct {
	Type                 string                `json:"type"`
	Required             []string              `json:"required"`
	AdditionalProperties bool                  `json:"additionalProperties"`
	Properties           map[string]schemaProp `json:"properties"`
}

type schemaDoc struct {
	Defs map[string]schemaDef `json:"$defs"`
}

// typeMatches reports whether a decoded JSON value satisfies a schema "type".
// JSON has one number type, so a decoded float64 satisfies both "number" and
// "integer" (the latter when it has no fractional part).
func typeMatches(value any, want string) bool {
	switch want {
	case "number":
		_, ok := value.(float64)
		return ok
	case "integer":
		f, ok := value.(float64)
		return ok && f == float64(int64(f))
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "":
		return true
	default:
		return false
	}
}

func TestSchemaMatchesWireTypes(t *testing.T) {
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	var doc schemaDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}

	// Fixtures are populated: zero values are not what crosses the wire, and
	// nil slices would marshal to null, misreporting the array shapes.
	when := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		def string
		typ any
	}{
		{"Filters", engine.Filters{
			Text: "invoice", Extensions: []string{".pdf"}, PathScope: "/x",
			SizeMinBytes: 1, SizeMaxBytes: 2, ModifiedAfter: when, ModifiedBefore: when, Limit: 5,
		}},
		{"Result", engine.Result{
			Path: "/x/a.pdf", Kind: engine.KindPDF, SizeBytes: 1, Mtime: when, Score: 2, Unfiltered: true,
		}},
		{"SearchResponse", engine.SearchResponse{Results: []engine.Result{{Path: "/x"}}}},
		{"Snippet", engine.Snippet{Path: "/x", Text: "hi", Truncated: true}},
		{"State", engine.State{AsOf: when, WatcherHealthy: true, Model: "m"}},
		{"Progress", engine.Progress{Running: true, Done: 1, Total: 2}},
		{"Capabilities", engine.Capabilities{OCR: true, DateFilters: true, SizeFilters: true, Scripts: []string{"latin"}}},
	}

	for _, tc := range cases {
		t.Run(tc.def, func(t *testing.T) {
			def, ok := doc.Defs[tc.def]
			if !ok {
				t.Fatalf("schema has no $defs.%s", tc.def)
			}
			if def.Type != "object" {
				t.Fatalf("$defs.%s type = %q, want object", tc.def, def.Type)
			}
			if def.AdditionalProperties {
				t.Errorf("$defs.%s allows additionalProperties; wire types are closed", tc.def)
			}

			encoded, err := json.Marshal(tc.typ)
			if err != nil {
				t.Fatalf("marshal %s: %v", tc.def, err)
			}
			var got map[string]any
			if err := json.Unmarshal(encoded, &got); err != nil {
				t.Fatalf("re-decode %s: %v", tc.def, err)
			}

			// Every emitted key must be declared in the schema.
			for key := range got {
				if _, declared := def.Properties[key]; !declared {
					t.Errorf("%s emits json key %q absent from the schema", tc.def, key)
				}
			}
			// Every schema-required key must actually be emitted.
			for _, req := range def.Required {
				if _, present := got[req]; !present {
					t.Errorf("%s is missing required key %q at its zero value", tc.def, req)
				}
			}
			// Emitted values must match their declared JSON type, and any
			// date-time field must actually parse as RFC 3339.
			for key, value := range got {
				prop, declared := def.Properties[key]
				if !declared {
					continue
				}
				if !typeMatches(value, prop.Type) {
					t.Errorf("%s key %q value %v does not satisfy schema type %q", tc.def, key, value, prop.Type)
				}
				if prop.Format == "date-time" {
					s, ok := value.(string)
					if !ok {
						t.Errorf("%s key %q format date-time but not a string", tc.def, key)
						continue
					}
					if _, err := time.Parse(time.RFC3339, s); err != nil {
						t.Errorf("%s key %q = %q is not RFC 3339", tc.def, key, s)
					}
				}
			}
		})
	}
}

// TestSchemaDefsCoverAllWireTypes guards the reverse drift: a schema $def
// added without a matching Go assertion above would go unchecked.
func TestSchemaDefsCoverAllWireTypes(t *testing.T) {
	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	var doc schemaDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}
	known := map[string]bool{
		"Filters": true, "Result": true, "SearchResponse": true,
		"Snippet": true, "State": true, "Progress": true, "Capabilities": true,
	}
	var unknown []string
	for name := range doc.Defs {
		if !known[name] {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	if len(unknown) > 0 {
		t.Errorf("schema defines %v with no corresponding contract case", unknown)
	}
}
