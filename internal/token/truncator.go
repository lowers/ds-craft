package token

import (
	"fmt"
	"strings"
)

// Truncator handles intelligent truncation of tool outputs.
type Truncator struct {
	maxTokensPerTool int
	keepHead         int // tokens to keep from the start
	keepTail         int // tokens to keep from the end
}

// NewTruncator creates a new truncator with the given limits.
// maxTokensPerTool is the maximum tokens allowed for a single tool output.
func NewTruncator(maxTokensPerTool int) *Truncator {
	if maxTokensPerTool <= 0 {
		maxTokensPerTool = 4096 // default 4K tokens per tool
	}
	return &Truncator{
		maxTokensPerTool: maxTokensPerTool,
		keepHead:         maxTokensPerTool / 4, // keep 25% from start
		keepTail:         maxTokensPerTool / 4, // keep 25% from end
	}
}

// TruncateResult truncates a tool result to fit within the token budget.
// It preserves the beginning and end of the output, which typically contain
// the most important information.
func (t *Truncator) TruncateResult(result string, toolName string) string {
	tokens := EstimateTokens(result)
	if tokens <= t.maxTokensPerTool {
		return result
	}

	// Apply tool-specific truncation strategy
	switch toolName {
	case "read_file":
		return t.truncateFile(result)
	case "shell_exec":
		return t.truncateShell(result)
	default:
		return t.truncateGeneric(result)
	}
}

// truncateFile truncates file content, preserving structure.
func (t *Truncator) truncateFile(content string) string {
	lines := strings.Split(content, "\n")
	totalLines := len(lines)

	// Calculate how many lines we can keep
	maxLines := t.maxTokensPerTool * 4 / 80 // rough estimate: 80 chars per line
	if maxLines < 10 {
		maxLines = 10
	}

	if totalLines <= maxLines {
		return content
	}

	keepLines := maxLines / 2
	head := strings.Join(lines[:keepLines], "\n")
	tail := strings.Join(lines[totalLines-keepLines:], "\n")

	return fmt.Sprintf("%s\n\n... [truncated %d lines] ...\n\n%s",
		head, totalLines-maxLines, tail)
}

// truncateShell truncates shell output, preserving exit status.
func (t *Truncator) truncateShell(output string) string {
	lines := strings.Split(output, "\n")
	totalLines := len(lines)

	maxLines := t.maxTokensPerTool * 4 / 80
	if maxLines < 10 {
		maxLines = 10
	}

	if totalLines <= maxLines {
		return output
	}

	keepLines := maxLines / 2
	head := strings.Join(lines[:keepLines], "\n")
	tail := strings.Join(lines[totalLines-keepLines:], "\n")

	return fmt.Sprintf("%s\n\n... [truncated %d lines of output] ...\n\n%s",
		head, totalLines-maxLines, tail)
}

// truncateGeneric applies generic truncation.
func (t *Truncator) truncateGeneric(content string) string {
	chars := len(content)
	maxChars := t.maxTokensPerTool * 4 // 4 chars per token

	if chars <= maxChars {
		return content
	}

	keepChars := maxChars / 2
	head := content[:keepChars]
	tail := content[chars-keepChars:]

	return fmt.Sprintf("%s\n\n... [truncated %d chars] ...\n\n%s",
		head, chars-maxChars, tail)
}

// TruncateMessages truncates tool results in a message list to fit a token budget.
func (t *Truncator) TruncateMessages(messages []interface{}, tokenBudget int) []interface{} {
	// This is a placeholder for future implementation
	// that would truncate multiple tool results to fit within a total budget
	return messages
}
