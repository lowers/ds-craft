package token

import (
	"fmt"
	"strings"

	"github.com/zhangli/ds-craft/internal/api"
)

// Counter tracks token usage across a conversation.
type Counter struct {
	maxTokens int
	usage     Usage
}

// Usage holds token usage statistics.
type Usage struct {
	SystemTokens  int // system prompt tokens
	UserTokens    int // user message tokens
	AssistantTokens int // assistant response tokens
	ToolTokens    int // tool call/result tokens
	TotalTokens   int // total tokens used
}

// NewCounter creates a new token counter.
func NewCounter(maxTokens int) *Counter {
	if maxTokens <= 0 {
		maxTokens = 1048576 // 1M default
	}
	return &Counter{
		maxTokens: maxTokens,
	}
}

// EstimateTokens provides a rough token count estimate (4 chars ≈ 1 token).
func EstimateTokens(text string) int {
	return len(text) / 4
}

// EstimateMessages estimates tokens for a list of messages.
func EstimateMessages(messages []api.Message) Usage {
	var usage Usage
	for _, msg := range messages {
		tokens := EstimateTokens(msg.Content)
		// Add tokens for tool calls
		for _, tc := range msg.ToolCalls {
			tokens += EstimateTokens(tc.Function.Name) + EstimateTokens(tc.Function.Arguments)
		}

		switch msg.Role {
		case "system":
			usage.SystemTokens += tokens
		case "user":
			usage.UserTokens += tokens
		case "assistant":
			usage.AssistantTokens += tokens
		case "tool":
			usage.ToolTokens += tokens
		}
		usage.TotalTokens += tokens
	}
	return usage
}

// Update recalculates usage from the current message history.
func (c *Counter) Update(messages []api.Message) {
	c.usage = EstimateMessages(messages)
}

// Usage returns the current usage statistics.
func (c *Counter) Usage() Usage {
	return c.usage
}

// MaxTokens returns the maximum token limit.
func (c *Counter) MaxTokens() int {
	return c.maxTokens
}

// Remaining returns the estimated remaining tokens.
func (c *Counter) Remaining() int {
	remaining := c.maxTokens - c.usage.TotalTokens
	if remaining < 0 {
		return 0
	}
	return remaining
}

// UsagePercent returns the usage as a percentage (0-100).
func (c *Counter) UsagePercent() float64 {
	if c.maxTokens == 0 {
		return 0
	}
	return float64(c.usage.TotalTokens) / float64(c.maxTokens) * 100
}

// IsNearLimit returns true if usage exceeds the threshold.
func (c *Counter) IsNearLimit(threshold float64) bool {
	return c.UsagePercent() >= threshold*100
}

// StatusLine returns a formatted status line for the TUI.
func (c *Counter) StatusLine() string {
	used := formatTokens(c.usage.TotalTokens)
	total := formatTokens(c.maxTokens)
	percent := c.UsagePercent()

	var status string
	switch {
	case percent >= 90:
		status = "CRITICAL"
	case percent >= 75:
		status = "HIGH"
	case percent >= 50:
		status = "MODERATE"
	default:
		status = "OK"
	}

	return fmt.Sprintf("Tokens: %s/%s (%.1f%% %s)", used, total, percent, status)
}

// formatTokens formats a token count for display.
func formatTokens(n int) string {
	if n >= 1000000 {
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
	if n >= 1000 {
		return fmt.Sprintf("%.1fK", float64(n)/1000)
	}
	return fmt.Sprintf("%d", n)
}

// Summary returns a detailed usage summary.
func (c *Counter) Summary() string {
	var sb strings.Builder
	sb.WriteString("Token Usage Summary:\n")
	sb.WriteString(fmt.Sprintf("  System:    %s\n", formatTokens(c.usage.SystemTokens)))
	sb.WriteString(fmt.Sprintf("  User:      %s\n", formatTokens(c.usage.UserTokens)))
	sb.WriteString(fmt.Sprintf("  Assistant: %s\n", formatTokens(c.usage.AssistantTokens)))
	sb.WriteString(fmt.Sprintf("  Tools:     %s\n", formatTokens(c.usage.ToolTokens)))
	sb.WriteString(fmt.Sprintf("  Total:     %s / %s (%.1f%%)\n",
		formatTokens(c.usage.TotalTokens),
		formatTokens(c.maxTokens),
		c.UsagePercent()))
	return sb.String()
}
