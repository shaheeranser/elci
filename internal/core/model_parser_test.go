package core

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (transport transportFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestModelInterpreterRetriesSchemaRejection(t *testing.T) {
	count := 0
	today := time.Date(2026, time.December, 6, 0, 0, 0, 0, time.UTC)
	interpreter, err := NewModelInterpreter(config.Config{
		ModelURL: "http://model.invalid", ModelID: "fixture-model",
	}, transportFunc(func(request *http.Request) (*http.Response, error) {
		count++
		if request.Method != http.MethodPost || request.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected request %s %s", request.Method, request.URL)
		}
		var payload struct {
			Model     string `json:"model"`
			Reasoning string `json:"reasoning_effort"`
			Stream    bool   `json:"stream"`
			Format    struct {
				Type       string          `json:"type"`
				JSONSchema json.RawMessage `json:"json_schema"`
			} `json:"response_format"`
			Messages []struct{ Role, Content string } `json:"messages"`
		}
		defer request.Body.Close()
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Model != "fixture-model" || payload.Reasoning != "none" || payload.Stream ||
			len(payload.Messages) != 2 || !strings.Contains(payload.Messages[0].Content, "2026-12-06") ||
			payload.Messages[1].Content != "pictures from last year" {
			t.Fatalf("unexpected payload: %+v", payload)
		}
		if count == 1 {
			if payload.Format.Type != "json_schema" || !strings.Contains(string(payload.Format.JSONSchema), "modified_before") {
				t.Fatalf("expected constrained search schema: %+v", payload.Format)
			}
			return &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader("unsupported format"))}, nil
		}
		if payload.Format.Type != "json_object" || len(payload.Format.JSONSchema) != 0 || count != 2 {
			t.Fatalf("unexpected fallback: %+v, call %d", payload.Format, count)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(
			`{"choices":[{"message":{"content":"{\"text\":\"pictures\"}"},"finish_reason":"stop"}]}`))}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	got, err := interpreter.Interpret(context.Background(), "pictures from last year", today)
	if err != nil || got.Kind != Search || count != 2 {
		t.Fatalf("interpret: %+v, %v, %d calls", got, err, count)
	}
	want := `{"ext":["jpg","jpeg","png"],"modified_after":"2025-01-01","modified_before":"2026-01-01","text":"pictures"}`
	if string(got.Parsed) != want {
		t.Fatalf("got %s; want %s", got.Parsed, want)
	}
}

func TestModelInterpreterDoesNotRetryServerFailure(t *testing.T) {
	count := 0
	interpreter, err := NewModelInterpreter(config.Config{ModelURL: "http://model.invalid"},
		transportFunc(func(request *http.Request) (*http.Response, error) {
			count++
			request.Body.Close()
			return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
		}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = interpreter.Interpret(context.Background(), "find notes", time.Time{})
	if err == nil || !strings.Contains(err.Error(), "503") || count != 1 {
		t.Fatalf("interpret error = %v, %d calls", err, count)
	}
}
