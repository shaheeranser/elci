// Package model sends constrained completions to an OpenAI-compatible model server.
package model

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	requestTimeout   = 2 * time.Minute
	maxResponseBytes = 1 << 20
)

type Client struct {
	endpoint string
	modelID  string
	http     *http.Client
}

func NewClient(baseURL, modelID string, transport http.RoundTripper) (*Client, error) {
	base, err := url.Parse(baseURL)
	if err != nil || base.Hostname() == "" || base.User != nil ||
		(base.Scheme != "http" && base.Scheme != "https") || base.RawQuery != "" || base.Fragment != "" {
		return nil, errors.New("model server requires an HTTP(S) base URL without credentials, query, or fragment")
	}
	return &Client{
		endpoint: base.JoinPath("v1", "chat", "completions").String(),
		modelID:  modelID,
		http: &http.Client{
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type namedSchema struct {
	Name   string          `json:"name"`
	Schema json.RawMessage `json:"schema"`
}

type responseFormat struct {
	Type       string       `json:"type"`
	JSONSchema *namedSchema `json:"json_schema,omitempty"`
}

type completionRequest struct {
	Model        string         `json:"model,omitempty"`
	Messages     []message      `json:"messages"`
	Temperature  float64        `json:"temperature"`
	MaxTokens    int            `json:"max_tokens"`
	Stream       bool           `json:"stream"`
	Format       responseFormat `json:"response_format"`
	Reasoning    string         `json:"reasoning_effort"`
	TemplateArgs struct {
		Thinking bool `json:"enable_thinking"`
	} `json:"chat_template_kwargs"`
}

type completionResponse struct {
	Choices []struct {
		Message      message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
}

// Complete shares one deadline across the constrained request and its
// json_object fallback. The interpreter validates the returned fields.
func (client *Client) Complete(ctx context.Context, prompt, input string, schema json.RawMessage) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	payload := completionRequest{
		Model:     client.modelID,
		Messages:  []message{{Role: "system", Content: prompt}, {Role: "user", Content: input}},
		MaxTokens: 300,
		Format:    responseFormat{Type: "json_schema", JSONSchema: &namedSchema{Name: "elci_output", Schema: schema}},
		Reasoning: "none",
	}
	content, status, err := client.request(ctx, payload)
	if status == http.StatusBadRequest {
		payload.Format = responseFormat{Type: "json_object"}
		content, _, err = client.request(ctx, payload)
	}
	return content, err
}

func (client *Client) request(ctx context.Context, payload completionRequest) (json.RawMessage, int, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, fmt.Errorf("encode model request: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("prepare model request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	response, err := client.http.Do(request)
	if err != nil {
		return nil, 0, fmt.Errorf("send model request: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, response.StatusCode, fmt.Errorf("model endpoint returned HTTP %d", response.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return nil, 0, fmt.Errorf("read model response: %w", err)
	}
	if len(data) > maxResponseBytes {
		return nil, 0, errors.New("model response exceeds size limit")
	}
	var decoded completionResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, 0, fmt.Errorf("decode model response: %w", err)
	}
	if len(decoded.Choices) != 1 {
		return nil, 0, errors.New("model response requires exactly one choice")
	}
	choice := decoded.Choices[0]
	if choice.FinishReason != "" && choice.FinishReason != "stop" {
		return nil, 0, fmt.Errorf("model output unfinished: %s", choice.FinishReason)
	}
	content := json.RawMessage(strings.TrimSpace(choice.Message.Content))
	if len(content) == 0 || content[0] != '{' || !json.Valid(content) {
		return nil, 0, errors.New("model content must be a JSON object")
	}
	return content, response.StatusCode, nil
}
