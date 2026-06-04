package token

import (
	"strings"
	"testing"
)

func TestTruncatorSmallContent(t *testing.T) {
	truncator := NewTruncator(100)

	content := "short content"
	result := truncator.TruncateResult(content, "read_file")
	if result != content {
		t.Errorf("Small content should not be truncated, got %q", result)
	}
}

func TestTruncatorLargeContent(t *testing.T) {
	truncator := NewTruncator(50) // 50 tokens = 200 chars

	// Create multi-line content that exceeds 50 tokens
	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" // 40 chars per line
	}
	content := strings.Join(lines, "\n")

	result := truncator.TruncateResult(content, "read_file")
	if result == content {
		t.Error("Large content should be truncated")
	}
	if !strings.Contains(result, "truncated") {
		t.Error("Truncated content should contain 'truncated' marker")
	}
}

func TestTruncatorReadFile(t *testing.T) {
	truncator := NewTruncator(50)

	// Create multi-line content
	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "line content here"
	}
	content := strings.Join(lines, "\n")

	result := truncator.TruncateResult(content, "read_file")
	if result == content {
		t.Error("Large file content should be truncated")
	}
	if !strings.Contains(result, "truncated") {
		t.Error("Truncated content should contain 'truncated' marker")
	}
}

func TestTruncatorShellExec(t *testing.T) {
	truncator := NewTruncator(50)

	// Create multi-line output
	lines := make([]string, 100)
	for i := range lines {
		lines[i] = "output line"
	}
	content := strings.Join(lines, "\n")

	result := truncator.TruncateResult(content, "shell_exec")
	if result == content {
		t.Error("Large shell output should be truncated")
	}
	if !strings.Contains(result, "truncated") {
		t.Error("Truncated content should contain 'truncated' marker")
	}
}

func TestTruncatorGeneric(t *testing.T) {
	truncator := NewTruncator(50)

	content := strings.Repeat("x", 300)
	result := truncator.TruncateResult(content, "other_tool")
	if result == content {
		t.Error("Large content should be truncated")
	}
	if !strings.Contains(result, "truncated") {
		t.Error("Truncated content should contain 'truncated' marker")
	}
}

func TestNewTruncatorDefaults(t *testing.T) {
	truncator := NewTruncator(0)
	if truncator.maxTokensPerTool != 4096 {
		t.Errorf("Default maxTokensPerTool = %d, want 4096", truncator.maxTokensPerTool)
	}
}
