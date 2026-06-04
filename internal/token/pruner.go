package token

import (
	"github.com/zhangli/ds-craft/internal/api"
)

// Pruner optimizes message history to reduce token usage.
type Pruner struct {
	maxToolResultTokens int
	keepRecentRounds    int
}

// NewPruner creates a new history pruner.
func NewPruner(maxToolResultTokens int, keepRecentRounds int) *Pruner {
	if maxToolResultTokens <= 0 {
		maxToolResultTokens = 4096
	}
	if keepRecentRounds <= 0 {
		keepRecentRounds = 10
	}
	return &Pruner{
		maxToolResultTokens: maxToolResultTokens,
		keepRecentRounds:    keepRecentRounds,
	}
}

// PruneHistory optimizes the message history by:
// 1. Truncating large tool results
// 2. Removing redundant tool call/result pairs
// 3. Keeping only recent rounds intact
func (p *Pruner) PruneHistory(messages []api.Message, truncator *Truncator) []api.Message {
	if len(messages) == 0 {
		return messages
	}

	// Find the split point: keep recent rounds intact
	keepCount := p.keepRecentRounds * 2 // user + assistant pairs
	if keepCount > len(messages) {
		keepCount = len(messages)
	}
	splitIndex := len(messages) - keepCount

	// Process old messages (truncate tool results)
	result := make([]api.Message, 0, len(messages))
	for i, msg := range messages {
		if i < splitIndex {
			// Old message: truncate tool results
			if msg.Role == "tool" && truncator != nil {
				msg.Content = truncator.TruncateResult(msg.Content, "")
			}
		}
		result = append(result, msg)
	}

	return result
}

// RemoveEmptyMessages removes messages with empty content (except tool calls).
func RemoveEmptyMessages(messages []api.Message) []api.Message {
	result := make([]api.Message, 0, len(messages))
	for _, msg := range messages {
		// Keep messages with content or tool calls
		if msg.Content != "" || len(msg.ToolCalls) > 0 || msg.Role == "tool" {
			result = append(result, msg)
		}
	}
	return result
}

// DeduplicateToolResults removes duplicate consecutive tool results.
func DeduplicateToolResults(messages []api.Message) []api.Message {
	if len(messages) <= 1 {
		return messages
	}

	result := make([]api.Message, 0, len(messages))
	var lastToolID string
	var lastContent string

	for _, msg := range messages {
		if msg.Role == "tool" {
			// Skip duplicate tool results
			if msg.ToolCallID == lastToolID && msg.Content == lastContent {
				continue
			}
			lastToolID = msg.ToolCallID
			lastContent = msg.Content
		} else {
			lastToolID = ""
			lastContent = ""
		}
		result = append(result, msg)
	}

	return result
}

// EstimateSavings estimates how many tokens would be saved by pruning.
func EstimateSavings(messages []api.Message, truncator *Truncator) int {
	// Estimate truncated tokens
	savedTokens := 0
	for _, msg := range messages {
		if msg.Role == "tool" {
			original := EstimateTokens(msg.Content)
			truncated := EstimateTokens(truncator.TruncateResult(msg.Content, ""))
			if original > truncated {
				savedTokens += original - truncated
			}
		}
	}

	return savedTokens
}
