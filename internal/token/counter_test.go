package token

import (
	"testing"

	"github.com/zhangli/ds-craft/internal/api"
)

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		text     string
		expected int
	}{
		{"", 0},
		{"hello", 1},        // 5 chars / 4 = 1
		{"hello world", 2},  // 11 chars / 4 = 2
		{"12345678", 2},     // 8 chars / 4 = 2
		{"123456789012", 3}, // 12 chars / 4 = 3
	}

	for _, tt := range tests {
		result := EstimateTokens(tt.text)
		if result != tt.expected {
			t.Errorf("EstimateTokens(%q) = %d, want %d", tt.text, result, tt.expected)
		}
	}
}

func TestCounterUpdate(t *testing.T) {
	counter := NewCounter(1000)

	messages := []api.Message{
		{Role: "system", Content: "You are a helpful assistant."},
		{Role: "user", Content: "Hello, how are you?"},
		{Role: "assistant", Content: "I'm doing well, thank you!"},
		{Role: "tool", Content: "tool result"},
	}

	counter.Update(messages)

	usage := counter.Usage()
	if usage.SystemTokens == 0 {
		t.Error("SystemTokens should not be 0")
	}
	if usage.UserTokens == 0 {
		t.Error("UserTokens should not be 0")
	}
	if usage.AssistantTokens == 0 {
		t.Error("AssistantTokens should not be 0")
	}
	if usage.ToolTokens == 0 {
		t.Error("ToolTokens should not be 0")
	}
	if usage.TotalTokens == 0 {
		t.Error("TotalTokens should not be 0")
	}
}

func TestCounterRemaining(t *testing.T) {
	counter := NewCounter(1000)

	messages := []api.Message{
		{Role: "user", Content: "Hello"}, // ~1 token
	}
	counter.Update(messages)

	remaining := counter.Remaining()
	if remaining <= 0 || remaining > 1000 {
		t.Errorf("Remaining() = %d, want between 0 and 1000", remaining)
	}
}

func TestCounterUsagePercent(t *testing.T) {
	counter := NewCounter(1000)

	messages := []api.Message{
		{Role: "user", Content: "Hello"},
	}
	counter.Update(messages)

	percent := counter.UsagePercent()
	if percent <= 0 || percent > 100 {
		t.Errorf("UsagePercent() = %f, want between 0 and 100", percent)
	}
}

func TestCounterIsNearLimit(t *testing.T) {
	counter := NewCounter(100)

	// Small usage - should not be near limit
	messages := []api.Message{
		{Role: "user", Content: "Hello"},
	}
	counter.Update(messages)

	if counter.IsNearLimit(0.8) {
		t.Error("Should not be near limit with small usage")
	}
}

func TestCounterStatusLine(t *testing.T) {
	counter := NewCounter(1000)

	messages := []api.Message{
		{Role: "user", Content: "Hello"},
	}
	counter.Update(messages)

	status := counter.StatusLine()
	if status == "" {
		t.Error("StatusLine() should not be empty")
	}
}

func TestCounterSummary(t *testing.T) {
	counter := NewCounter(1000)

	messages := []api.Message{
		{Role: "system", Content: "System prompt"},
		{Role: "user", Content: "User message"},
		{Role: "assistant", Content: "Assistant response"},
	}
	counter.Update(messages)

	summary := counter.Summary()
	if summary == "" {
		t.Error("Summary() should not be empty")
	}
}

func TestFormatTokens(t *testing.T) {
	tests := []struct {
		n        int
		expected string
	}{
		{0, "0"},
		{100, "100"},
		{1000, "1.0K"},
		{1500, "1.5K"},
		{1000000, "1.0M"},
		{1500000, "1.5M"},
	}

	for _, tt := range tests {
		result := formatTokens(tt.n)
		if result != tt.expected {
			t.Errorf("formatTokens(%d) = %q, want %q", tt.n, result, tt.expected)
		}
	}
}
