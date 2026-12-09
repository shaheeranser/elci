package core

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/model"
)

const searchSchema = `{
  "type": "object",
  "required": ["text"],
  "additionalProperties": false,
  "properties": {
    "text": {"type": "string"},
    "ext": {"type": "array", "items": {"type": "string"}},
    "scope": {"type": "string"},
    "size_min_mb": {"type": "number"},
    "modified_after": {"type": "string"},
    "modified_before": {"type": "string"},
    "limit": {"type": "integer"}
  }
}`

const actionSchema = `{
  "type": "object",
  "required": ["key", "value"],
  "additionalProperties": false,
  "properties": {
    "key": {"type": "string"},
    "value": {"type": "string"}
  }
}`

type modelParser struct{ client *model.Client }

// NewModelInterpreter wires the runtime parser without initiating a model request.
func NewModelInterpreter(settings config.Config, transport http.RoundTripper) (Interpreter, error) {
	client, err := model.NewClient(settings.ModelURL, settings.ModelID, transport)
	if err != nil {
		return Interpreter{}, err
	}
	return NewInterpreter(modelParser{client}, settings)
}

func (parser modelParser) Parse(ctx context.Context, kind Kind, input string, today time.Time) (json.RawMessage, error) {
	switch kind {
	case Search:
		prompt := "Extract a JSON search object. Return only the keywords in text and preserve Urdu script. " +
			"Use extensions without dots, include a folder scope only if named, and express sizes in megabytes. " +
			"Use YYYY-MM-DD for explicit dates."
		if !today.IsZero() {
			prompt += " Today is " + today.Format(time.DateOnly) + ". Use calendar boundaries for relative periods."
		}
		return parser.client.Complete(ctx, prompt, input, json.RawMessage(searchSchema))
	case Action:
		const prompt = "Extract a JSON proposal for a GNOME desktop setting. Use the setting schema and key as one string separated by a space, and the requested value as a string. Return only key and value."
		return parser.client.Complete(ctx, prompt, input, json.RawMessage(actionSchema))
	default:
		return nil, fmt.Errorf("model parser does not handle %q", kind)
	}
}
