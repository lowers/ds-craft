package api

import (
	"encoding/json"
	"testing"
)

func TestToolCallSerialization(t *testing.T) {
	// Test that ToolCall serializes/deserializes correctly.
	tc := ToolCall{
		ID:   "call_123",
		Type: "function",
		Function: ToolCallFunction{
			Name:      "read_file",
			Arguments: `{"path":"/tmp/test.go"}`,
		},
	}

	data, err := json.Marshal(tc)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var decoded ToolCall
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.ID != "call_123" {
		t.Fatalf("expected ID 'call_123', got %q", decoded.ID)
	}
	if decoded.Function.Name != "read_file" {
		t.Fatalf("expected name 'read_file', got %q", decoded.Function.Name)
	}
}

func TestMessageWithToolCalls(t *testing.T) {
	msg := Message{
		Role:    "assistant",
		Content: "Let me read the file.",
		ToolCalls: []ToolCall{
			{
				ID:   "call_1",
				Type: "function",
				Function: ToolCallFunction{
					Name:      "read_file",
					Arguments: `{"path":"main.go"}`,
				},
			},
		},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var decoded Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Role != "assistant" {
		t.Fatalf("expected role 'assistant', got %q", decoded.Role)
	}
	if len(decoded.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(decoded.ToolCalls))
	}
	if decoded.ToolCalls[0].Function.Name != "read_file" {
		t.Fatalf("expected 'read_file', got %q", decoded.ToolCalls[0].Function.Name)
	}
}

func TestToolResultMessage(t *testing.T) {
	msg := Message{
		Role:       "tool",
		ToolCallID: "call_1",
		Content:    "file contents here",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var decoded Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if decoded.Role != "tool" {
		t.Fatalf("expected role 'tool', got %q", decoded.Role)
	}
	if decoded.ToolCallID != "call_1" {
		t.Fatalf("expected tool_call_id 'call_1', got %q", decoded.ToolCallID)
	}
}

func TestChatRequestWithTools(t *testing.T) {
	req := ChatRequest{
		Model: "deepseek-v4-flash",
		Messages: []Message{
			{Role: "user", Content: "read main.go"},
		},
		Stream: true,
		Tools: []Tool{
			{
				Type: "function",
				Function: ToolFunction{
					Name:        "read_file",
					Description: "Read a file",
					Parameters: map[string]any{
						"type": "object",
						"properties": map[string]any{
							"path": map[string]any{"type": "string"},
						},
						"required": []string{"path"},
					},
				},
			},
		},
		ToolChoice: "auto",
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}

	var decoded ChatRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}

	if len(decoded.Tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(decoded.Tools))
	}
	if decoded.Tools[0].Function.Name != "read_file" {
		t.Fatalf("expected 'read_file', got %q", decoded.Tools[0].Function.Name)
	}
	if decoded.ToolChoice != "auto" {
		t.Fatalf("expected tool_choice 'auto', got %q", decoded.ToolChoice)
	}
}

func TestStreamEventWithToolCalls(t *testing.T) {
	evt := StreamEvent{
		FinishReason: "tool_calls",
		ToolCalls: []ToolCall{
			{
				ID:   "call_1",
				Type: "function",
				Function: ToolCallFunction{
					Name:      "write_file",
					Arguments: `{"path":"test.go","content":"package main"}`,
				},
			},
		},
	}

	if evt.FinishReason != "tool_calls" {
		t.Fatalf("expected 'tool_calls', got %q", evt.FinishReason)
	}
	if len(evt.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(evt.ToolCalls))
	}
}
