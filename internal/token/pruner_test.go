package token

import (
	"strings"
	"testing"

	"github.com/zhangli/ds-craft/internal/api"
)

func TestPrunerPruneHistory(t *testing.T) {
	truncator := NewTruncator(50)
	pruner := NewPruner(50, 2)

	messages := []api.Message{
		{Role: "user", Content: "old message 1"},
		{Role: "assistant", Content: "old response 1"},
		{Role: "user", Content: "old message 2"},
		{Role: "assistant", Content: "old response 2"},
		{Role: "user", Content: "recent message"},
		{Role: "assistant", Content: "recent response"},
	}

	result := pruner.PruneHistory(messages, truncator)
	if len(result) != len(messages) {
		t.Errorf("PruneHistory returned %d messages, want %d", len(result), len(messages))
	}
}

func TestPrunerEmptyHistory(t *testing.T) {
	truncator := NewTruncator(50)
	pruner := NewPruner(50, 2)

	result := pruner.PruneHistory(nil, truncator)
	if len(result) != 0 {
		t.Errorf("PruneHistory(nil) returned %d messages, want 0", len(result))
	}
}

func TestRemoveEmptyMessages(t *testing.T) {
	messages := []api.Message{
		{Role: "user", Content: "hello"},
		{Role: "assistant", Content: ""},
		{Role: "user", Content: "world"},
		{Role: "tool", Content: ""},
	}

	result := RemoveEmptyMessages(messages)
	// Should keep user/hello, user/world, and tool (even if empty)
	if len(result) != 3 {
		t.Errorf("RemoveEmptyMessages returned %d messages, want 3", len(result))
	}
}

func TestDeduplicateToolResults(t *testing.T) {
	messages := []api.Message{
		{Role: "user", Content: "hello"},
		{Role: "tool", ToolCallID: "1", Content: "result"},
		{Role: "tool", ToolCallID: "1", Content: "result"}, // duplicate
		{Role: "tool", ToolCallID: "2", Content: "result2"},
	}

	result := DeduplicateToolResults(messages)
	if len(result) != 3 {
		t.Errorf("DeduplicateToolResults returned %d messages, want 3", len(result))
	}
}

func TestEstimateSavings(t *testing.T) {
	truncator := NewTruncator(50)

	messages := []api.Message{
		{Role: "user", Content: "hello"},
		{Role: "tool", Content: strings.Repeat("x", 500)}, // large tool result
	}

	savings := EstimateSavings(messages, truncator)
	if savings <= 0 {
		t.Errorf("EstimateSavings = %d, want > 0", savings)
	}
}

func TestNewPrunerDefaults(t *testing.T) {
	pruner := NewPruner(0, 0)
	if pruner.maxToolResultTokens != 4096 {
		t.Errorf("Default maxToolResultTokens = %d, want 4096", pruner.maxToolResultTokens)
	}
	if pruner.keepRecentRounds != 10 {
		t.Errorf("Default keepRecentRounds = %d, want 10", pruner.keepRecentRounds)
	}
}
