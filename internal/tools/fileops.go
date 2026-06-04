package tools

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/zhangli/ds-craft/internal/api"
)

// ReadFileTool reads file contents with optional offset and limit.
type ReadFileTool struct {
	Guard *Guard // optional, for path protection
}

func (t *ReadFileTool) Name() string { return "read_file" }
func (t *ReadFileTool) ReadOnly() bool { return true }

func (t *ReadFileTool) Definition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        "read_file",
			Description: "Read the contents of a file at the given path.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Absolute or relative file path",
					},
					"offset": map[string]any{
						"type":        "integer",
						"description": "Line number to start from (0-based)",
					},
					"limit": map[string]any{
						"type":        "integer",
						"description": "Max lines to read (default: all)",
					},
				},
				"required": []string{"path"},
			},
		},
	}
}

func (t *ReadFileTool) Execute(args map[string]any) (string, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return "", fmt.Errorf("read_file: path is required")
	}
	// Guard check: block reading forbidden paths
	if t.Guard != nil {
		level, reason := t.Guard.Check(path)
		if level == LevelForbidden {
			return "", fmt.Errorf("read_file: BLOCKED — %s", reason)
		}
	}

	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("read_file: %w", err)
	}
	defer f.Close()

	var offset, limit int
	if v, ok := args["offset"]; ok {
		offset = toInt(v)
	}
	if v, ok := args["limit"]; ok {
		limit = toInt(v)
	}

	var sb strings.Builder
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNum := 0
	read := 0

	for scanner.Scan() {
		if lineNum < offset {
			lineNum++
			continue
		}
		if limit > 0 && read >= limit {
			break
		}
		sb.WriteString(scanner.Text())
		sb.WriteByte('\n')
		lineNum++
		read++
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read_file: scan error: %w", err)
	}
	return sb.String(), nil
}

// WriteFileTool creates or overwrites a file.
type WriteFileTool struct {
	Guard *Guard // optional, for path protection
}

func (t *WriteFileTool) Name() string { return "write_file" }
func (t *WriteFileTool) ReadOnly() bool { return false }

func (t *WriteFileTool) Definition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        "write_file",
			Description: "Write content to a file, creating parent directories if needed.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Absolute or relative file path",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Content to write",
					},
				},
				"required": []string{"path", "content"},
			},
		},
	}
}

func (t *WriteFileTool) Execute(args map[string]any) (string, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return "", fmt.Errorf("write_file: path is required")
	}
	// Guard check: block forbidden paths
	if t.Guard != nil {
		level, reason := t.Guard.Check(path)
		if level == LevelForbidden {
			return "", fmt.Errorf("write_file: BLOCKED — %s", reason)
		}
	}
	content, _ := args["content"].(string)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("write_file: mkdir: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return "", fmt.Errorf("write_file: %w", err)
	}
	return fmt.Sprintf("Wrote %d bytes to %s", len(content), path), nil
}

// EditFileTool performs a surgical text replacement in a file.
type EditFileTool struct {
	Guard *Guard // optional, for path protection
}

func (t *EditFileTool) Name() string { return "edit_file" }
func (t *EditFileTool) ReadOnly() bool { return false }

func (t *EditFileTool) Definition() api.Tool {
	return api.Tool{
		Type: "function",
		Function: api.ToolFunction{
			Name:        "edit_file",
			Description: "Replace the first occurrence of old_text with new_text in a file.",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Absolute or relative file path",
					},
					"old_text": map[string]any{
						"type":        "string",
						"description": "Text to find (first occurrence)",
					},
					"new_text": map[string]any{
						"type":        "string",
						"description": "Replacement text",
					},
				},
				"required": []string{"path", "old_text", "new_text"},
			},
		},
	}
}

func (t *EditFileTool) Execute(args map[string]any) (string, error) {
	path, _ := args["path"].(string)
	if path == "" {
		return "", fmt.Errorf("edit_file: path is required")
	}
	// Guard check: block forbidden paths
	if t.Guard != nil {
		level, reason := t.Guard.Check(path)
		if level == LevelForbidden {
			return "", fmt.Errorf("edit_file: BLOCKED — %s", reason)
		}
	}
	oldText, _ := args["old_text"].(string)
	newText, _ := args["new_text"].(string)

	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("edit_file: %w", err)
	}

	content := string(data)
	idx := strings.Index(content, oldText)
	if idx == -1 {
		return "", fmt.Errorf("edit_file: old_text not found in %s", path)
	}

	updated := content[:idx] + newText + content[idx+len(oldText):]
	if err := os.WriteFile(path, []byte(updated), 0644); err != nil {
		return "", fmt.Errorf("edit_file: %w", err)
	}

	return fmt.Sprintf("Replaced text in %s (%d -> %d bytes)", path, len(oldText), len(newText)), nil
}

// toInt converts various numeric types to int.
func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	case string:
		i, _ := strconv.Atoi(n)
		return i
	default:
		return 0
	}
}
