package memory

import (
	"fmt"
	"strings"

	"github.com/zhangli/ds-craft/internal/api"
)

// Compressor handles conversation history compression.
// When the context approaches the token limit, it compresses old messages
// into a summary while keeping recent messages intact.
type Compressor struct {
	maxTokens        int
	compressThreshold float64
	recentRoundsKeep int
}

// NewCompressor creates a new compressor with the given settings.
func NewCompressor(maxTokens int, compressThreshold float64, recentRoundsKeep int) *Compressor {
	if maxTokens <= 0 {
		maxTokens = 1048576 // 1M default
	}
	if compressThreshold <= 0 || compressThreshold > 1 {
		compressThreshold = 0.85
	}
	if recentRoundsKeep <= 0 {
		recentRoundsKeep = 10
	}
	return &Compressor{
		maxTokens:        maxTokens,
		compressThreshold: compressThreshold,
		recentRoundsKeep: recentRoundsKeep,
	}
}

// EstimateTokens provides a rough token count estimate (4 chars ≈ 1 token).
func EstimateTokens(messages []api.Message) int {
	total := 0
	for _, m := range messages {
		total += len(m.Content)
		for _, tc := range m.ToolCalls {
			total += len(tc.Function.Name) + len(tc.Function.Arguments)
		}
	}
	return total / 4
}

// ShouldCompress returns true if the messages exceed the compression threshold.
func (c *Compressor) ShouldCompress(messages []api.Message) bool {
	tokens := EstimateTokens(messages)
	threshold := int(float64(c.maxTokens) * c.compressThreshold)
	return tokens > threshold
}

// CompressResult holds the outcome of a compression operation.
type CompressResult struct {
	Compressed []api.Message // the compressed history
	Summary    string        // the generated summary
	Removed    int           // number of messages removed
	Kept       int           // number of messages kept
}

// Compress splits messages into old (to summarize) and recent (to keep).
// Returns the split results; the caller should generate a summary from oldMessages
// and reconstruct the history.
func (c *Compressor) Compress(messages []api.Message) (oldMessages []api.Message, recentMessages []api.Message) {
	if len(messages) <= c.recentRoundsKeep*2 {
		// Not enough messages to compress
		return nil, messages
	}

	// Find the split point: keep recentRoundsKeep user-assistant pairs
	keepCount := c.recentRoundsKeep * 2
	if keepCount > len(messages) {
		keepCount = len(messages)
	}

	splitIndex := len(messages) - keepCount
	return messages[:splitIndex], messages[splitIndex:]
}

// BuildSummaryPrompt creates a prompt asking the model to summarize old messages.
func BuildSummaryPrompt(oldMessages []api.Message) string {
	var sb strings.Builder
	sb.WriteString("Please provide a concise summary of the following conversation. ")
	sb.WriteString("Focus on: key decisions made, code changes completed, errors encountered, and any pending tasks.\n\n")
	sb.WriteString("Conversation to summarize:\n")

	for _, msg := range oldMessages {
		switch msg.Role {
		case "user":
			fmt.Fprintf(&sb, "[User]: %s\n", truncate(msg.Content, 500))
		case "assistant":
			fmt.Fprintf(&sb, "[Assistant]: %s\n", truncate(msg.Content, 500))
		case "tool":
			fmt.Fprintf(&sb, "[Tool %s]: %s\n", msg.ToolCallID, truncate(msg.Content, 200))
		}
	}

	return sb.String()
}

// BuildCompressedHistory creates a new message history with the summary prepended.
func BuildCompressedHistory(summary string, recentMessages []api.Message) []api.Message {
	summaryMsg := api.Message{
		Role:    "system",
		Content: "[Conversation Summary]\n" + summary,
	}
	result := make([]api.Message, 0, 1+len(recentMessages))
	result = append(result, summaryMsg)
	result = append(result, recentMessages...)
	return result
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
