// Snippet over MCP: Kensaku's plain HTTP surface has no snippet route, so the
// adapter calls the read-only MCP endpoint (POST /mcp, JSON-RPC 2.0,
// tools/call read_snippet). The MCP response is SSE-framed ("event: message" +
// "data: {...}") and delivers a JSON *string* in content[0].text, which this
// file decodes into the interface Snippet.
package kensaku

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/shaheeranser/elci/internal/engine"
)

// mcpToolCall is a minimal MCP tools/call request.
type mcpToolCall struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      int            `json:"id"`
	Method  string         `json:"method"`
	Params  mcpToolCallArg `json:"params"`
}

type mcpToolCallArg struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

// mcpResponse is the subset of an MCP JSON-RPC response the adapter reads.
type mcpResponse struct {
	Result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// readSnippetPayload is the JSON string Kensaku puts in content[0].text.
type readSnippetPayload struct {
	Path      string `json:"path"`
	Text      string `json:"text"`
	Truncated bool   `json:"truncated"`
}

// SnippetBudgetCap is Kensaku's documented ceiling for read_snippet max_tokens
// (32–1024). A budget above it is clamped to the cap, and the returned excerpt
// is marked truncated because it cannot have delivered everything asked for.
const (
	// MinSnippetTokens and MaxSnippetTokens mirror Kensaku's read_snippet
	// bounds; the adapter converts its byte budget into a token request.
	MinSnippetTokens = 32
	MaxSnippetTokens = 1024
	// BytesPerToken is Kensaku's documented cap: text is capped at
	// max_tokens × 4 chars.
	BytesPerToken = 4
)

// Snippet returns a bounded excerpt for path, converting the caller's byte
// budget into a token request. An unknown path is ErrNotFound; a budget that
// cannot be honoured inside Kensaku's bounds is ErrOverBudget (01 R3).
func (a *Adapter) Snippet(ctx context.Context, path string, budgetBytes int) (engine.Snippet, error) {
	if err := engine.ContextError(ctx, "snippet"); err != nil {
		return engine.Snippet{}, err
	}
	if budgetBytes <= 0 {
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrOverBudget,
			fmt.Errorf("budget %d bytes is not positive", budgetBytes))
	}

	tokens := (budgetBytes + BytesPerToken - 1) / BytesPerToken // round up
	if tokens < MinSnippetTokens {
		tokens = MinSnippetTokens
	}
	capped := tokens > MaxSnippetTokens
	if capped {
		tokens = MaxSnippetTokens
	}

	body, err := json.Marshal(mcpToolCall{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: mcpToolCallArg{
			Name:      "read_snippet",
			Arguments: map[string]any{"path": path, "max_tokens": tokens},
		},
	})
	if err != nil {
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrUnreachable, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base+"/mcp", bytes.NewReader(body))
	if err != nil {
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrUnreachable, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	a.authorize(req)

	resp, err := a.client.Do(req)
	if err != nil {
		return engine.Snippet{}, transportError("snippet", ctx, err)
	}
	defer resp.Body.Close()

	if err := statusError("snippet", resp); err != nil {
		return engine.Snippet{}, err
	}

	payload, err := decodeMCPResponse(resp)
	if err != nil {
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrUnreachable, err)
	}

	// Kensaku reports an unindexed path as a JSON-RPC invalid-params error.
	if payload.Error != nil {
		if strings.Contains(strings.ToLower(payload.Error.Message), "not part of the index") {
			return engine.Snippet{}, engine.NewError("snippet", engine.ErrNotFound,
				fmt.Errorf("%s", payload.Error.Message))
		}
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrUnreachable,
			fmt.Errorf("mcp error %d: %s", payload.Error.Code, payload.Error.Message))
	}

	var inner readSnippetPayload
	if len(payload.Result.Content) == 0 {
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrNotFound,
			fmt.Errorf("empty snippet for %s", path))
	}
	if err := json.Unmarshal([]byte(payload.Result.Content[0].Text), &inner); err != nil {
		return engine.Snippet{}, engine.NewError("snippet", engine.ErrUnreachable,
			fmt.Errorf("decode snippet payload: %w", err))
	}

	// The token request rounds up to Kensaku's 32-token floor, so the returned
	// text can exceed the caller's byte budget. Re-clip to the budget on a rune
	// boundary so "bounded by budgetBytes" holds for every caller, not just
	// those asking for ≥128 bytes.
	text, clipped := truncateUTF8(inner.Text, budgetBytes)
	return engine.Snippet{
		Path:      inner.Path,
		Text:      text,
		Truncated: inner.Truncated || capped || clipped,
	}, nil
}

// truncateUTF8 returns s clipped to at most maxBytes without splitting a rune,
// and whether clipping occurred.
func truncateUTF8(s string, maxBytes int) (string, bool) {
	if maxBytes < 0 || len(s) <= maxBytes {
		return s, false
	}
	cut := maxBytes
	for cut > 0 && (s[cut]&0xC0) == 0x80 { // walk back off a continuation byte
		cut--
	}
	return s[:cut], true
}

// decodeMCPResponse reads an MCP response whether it arrives as a bare JSON
// body or SSE-framed ("event: message\ndata: {...}"). Kensaku's serve returns
// SSE; accept both so a JSON-mode transport also works.
func decodeMCPResponse(resp *http.Response) (mcpResponse, error) {
	var out mcpResponse

	if strings.Contains(resp.Header.Get("Content-Type"), "text/event-stream") {
		scanner := bufio.NewScanner(resp.Body)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" {
				continue
			}
			if err := json.Unmarshal([]byte(data), &out); err != nil {
				return mcpResponse{}, fmt.Errorf("decode sse data: %w", err)
			}
			return out, nil
		}
		if err := scanner.Err(); err != nil {
			return mcpResponse{}, fmt.Errorf("read sse: %w", err)
		}
		return mcpResponse{}, fmt.Errorf("no sse data frame in response")
	}

	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return mcpResponse{}, fmt.Errorf("decode json: %w", err)
	}
	return out, nil
}
