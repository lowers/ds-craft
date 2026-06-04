package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

// Config holds API connection parameters.
type Config struct {
	BaseURL    string
	APIKey     string
	Timeout    time.Duration
	MaxRetries int
}

// Tool represents a function definition sent to the API.
type Tool struct {
	Type     string       `json:"type"` // always "function"
	Function ToolFunction `json:"function"`
}

// ToolFunction describes a callable function.
type ToolFunction struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Parameters  any    `json:"parameters"` // JSON Schema object
}

// ToolCall represents a tool call in an assistant message.
type ToolCall struct {
	ID       string           `json:"id"`
	Type     string           `json:"type"` // "function"
	Function ToolCallFunction `json:"function"`
}

// ToolCallFunction holds the function name and arguments for a tool call.
type ToolCallFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // JSON string
}

// Message represents a chat message.
type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`   // assistant messages with tool calls
	ToolCallID string     `json:"tool_call_id,omitempty"` // tool result messages
}

// ChatRequest is the request body for /v1/chat/completions.
type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Stream      bool      `json:"stream"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	Tools       []Tool    `json:"tools,omitempty"`
	ToolChoice  string    `json:"tool_choice,omitempty"` // "auto", "none", "required"
}

// ChatChoice is a single completion choice.
type ChatChoice struct {
	Message struct {
		Content          string     `json:"content"`
		ReasoningContent string     `json:"reasoning_content"`
		ToolCalls        []ToolCall `json:"tool_calls"`
	} `json:"message"`
	Delta struct {
		Content          string     `json:"content"`
		ReasoningContent string     `json:"reasoning_content"`
		ToolCalls        []ToolCall `json:"tool_calls"`
	} `json:"delta"`
	FinishReason string `json:"finish_reason"`
}

// ChatResponse is the full API response.
type ChatResponse struct {
	Choices []ChatChoice `json:"choices"`
	Usage   struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

// StreamEvent is emitted for each SSE chunk.
type StreamEvent struct {
	Content          string     // Delta content
	ReasoningContent string     // Delta reasoning content (DeepSeek V4)
	FinishReason     string     // "stop", "length", "tool_calls", etc.
	Done             bool       // True when stream ends
	Error            error
	ToolCalls        []ToolCall // Accumulated tool calls (emitted when finish_reason is "tool_calls")
}

// Client wraps the DeepSeek API HTTP client.
type Client struct {
	cfg    Config
	http   *http.Client
}

// NewClient creates a new API client.
func NewClient(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 120 * time.Second
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// Chat sends a non-streaming chat request.
func (c *Client) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	req.Stream = false
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.doWithRetry(ctx, body, map[string]string{
		"Content-Type": "application/json",
		"Authorization": "Bearer " + c.cfg.APIKey,
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(errBody))
	}

	var chatResp ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &chatResp, nil
}

// ChatStream sends a streaming chat request and returns a channel of events.
func (c *Client) ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamEvent, error) {
	req.Stream = true
	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	resp, err := c.doWithRetry(ctx, body, map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + c.cfg.APIKey,
		"Accept":        "text/event-stream",
	})
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(errBody))
	}

	events := make(chan StreamEvent, 64)
	go c.readSSE(resp, events)
	return events, nil
}

// doWithRetry executes an HTTP request with exponential backoff on retryable errors.
// It creates a fresh request on each attempt to avoid body reader exhaustion.
func (c *Client) doWithRetry(ctx context.Context, body []byte, headers map[string]string) (*http.Response, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff(attempt - 1))
		}

		req, err := http.NewRequestWithContext(ctx, "POST", c.cfg.BaseURL+"/v1/chat/completions", bytes.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			if isRetryableError(err) && attempt < c.cfg.MaxRetries {
				lastErr = err
				continue
			}
			return nil, fmt.Errorf("do request: %w", err)
		}

		if isRetryableStatus(resp.StatusCode) && attempt < c.cfg.MaxRetries {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		}

		return resp, nil
	}
	return nil, fmt.Errorf("max retries (%d) exceeded, last error: %w", c.cfg.MaxRetries, lastErr)
}

// readSSE reads the SSE stream and emits events.
func (c *Client) readSSE(resp *http.Response, events chan<- StreamEvent) {
	defer resp.Body.Close()
	defer close(events)

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024) // 1MB max line

	// Accumulator for streaming tool calls, keyed by tool call index.
	var toolCallAccum map[int]*toolCallBuilder

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" {
			// Flush any remaining tool calls before signaling done.
			if len(toolCallAccum) > 0 {
				events <- StreamEvent{ToolCalls: collectToolCalls(toolCallAccum)}
				toolCallAccum = nil
			}
			events <- StreamEvent{Done: true}
			return
		}

		var chunk struct {
			Choices []struct {
				Delta struct {
					Content          string     `json:"content"`
					ReasoningContent string     `json:"reasoning_content"`
					ToolCalls        []toolCallChunk `json:"tool_calls"`
				} `json:"delta"`
				FinishReason string `json:"finish_reason"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue // skip malformed chunks
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.ReasoningContent != "" {
				events <- StreamEvent{ReasoningContent: choice.Delta.ReasoningContent}
			}
			if choice.Delta.Content != "" {
				events <- StreamEvent{Content: choice.Delta.Content}
			}
			// Accumulate tool call chunks.
			for _, tc := range choice.Delta.ToolCalls {
				if toolCallAccum == nil {
					toolCallAccum = make(map[int]*toolCallBuilder)
				}
				idx := tc.Index
				builder, ok := toolCallAccum[idx]
				if !ok {
					builder = &toolCallBuilder{}
					toolCallAccum[idx] = builder
				}
				if tc.ID != "" {
					builder.id = tc.ID
				}
				if tc.Function.Name != "" {
					builder.name = tc.Function.Name
				}
				builder.arguments.WriteString(tc.Function.Arguments)
			}
			if choice.FinishReason != "" {
				// Emit accumulated tool calls with the finish reason.
				if len(toolCallAccum) > 0 {
					events <- StreamEvent{
						FinishReason: choice.FinishReason,
						ToolCalls:    collectToolCalls(toolCallAccum),
					}
					toolCallAccum = nil
				} else {
					events <- StreamEvent{FinishReason: choice.FinishReason}
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		events <- StreamEvent{Error: fmt.Errorf("SSE scan error: %w", err)}
	}
	// Flush remaining tool calls if stream ended without [DONE].
	if len(toolCallAccum) > 0 {
		events <- StreamEvent{ToolCalls: collectToolCalls(toolCallAccum)}
	}
	events <- StreamEvent{Done: true}
}

// toolCallChunk is the delta.tool_calls element in a streamed chunk.
type toolCallChunk struct {
	Index    int              `json:"index"`
	ID       string           `json:"id"`
	Function toolCallFuncDelta `json:"function"`
}

type toolCallFuncDelta struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// toolCallBuilder accumulates a single tool call across multiple stream chunks.
type toolCallBuilder struct {
	id        string
	name      string
	arguments strings.Builder
}

// collectToolCalls converts the accumulator map to a sorted slice of ToolCall.
func collectToolCalls(accum map[int]*toolCallBuilder) []ToolCall {
	// Find max index for ordering.
	maxIdx := -1
	for idx := range accum {
		if idx > maxIdx {
			maxIdx = idx
		}
	}
	result := make([]ToolCall, 0, len(accum))
	for i := 0; i <= maxIdx; i++ {
		b, ok := accum[i]
		if !ok {
			continue
		}
		result = append(result, ToolCall{
			ID:   b.id,
			Type: "function",
			Function: ToolCallFunction{
				Name:      b.name,
				Arguments: b.arguments.String(),
			},
		})
	}
	return result
}

// backoff returns exponential backoff duration: 1s, 2s, 4s, ...
func backoff(attempt int) time.Duration {
	return time.Duration(1<<uint(attempt)) * time.Second
}

// isRetryableStatus checks if the HTTP status code warrants a retry.
func isRetryableStatus(code int) bool {
	return code == 429 || code == 500 || code == 502 || code == 503 || code == 504
}

// isRetryableError checks if the error is a transient network error.
func isRetryableError(err error) bool {
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}
	if opErr, ok := err.(*net.OpError); ok {
		return opErr.Temporary()
	}
	return false
}
