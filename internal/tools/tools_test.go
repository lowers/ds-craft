package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	r.Register(&ReadFileTool{})
	r.Register(&WriteFileTool{})
	r.Register(&EditFileTool{})
	r.Register(&ShellExecTool{})

	// Should have 4 tools.
	defs := r.Definitions()
	if len(defs) != 4 {
		t.Fatalf("expected 4 definitions, got %d", len(defs))
	}

	// ReadOnly definitions should only include ReadFileTool.
	roDefs := r.DefinitionsReadOnly()
	if len(roDefs) != 1 {
		t.Fatalf("expected 1 read-only definition, got %d", len(roDefs))
	}
	if roDefs[0].Function.Name != "read_file" {
		t.Fatalf("expected read_file, got %s", roDefs[0].Function.Name)
	}

	// FilterReadOnly should return a registry with only read-only tools.
	filtered := r.FilterReadOnly()
	if _, ok := filtered.Get("read_file"); !ok {
		t.Fatal("expected read_file in filtered registry")
	}
	if _, ok := filtered.Get("write_file"); ok {
		t.Fatal("write_file should not be in filtered registry")
	}
	if _, ok := filtered.Get("shell_exec"); ok {
		t.Fatal("shell_exec should not be in filtered registry")
	}
}

func TestReadFileTool(t *testing.T) {
	tool := &ReadFileTool{}
	if tool.Name() != "read_file" {
		t.Fatalf("expected read_file, got %s", tool.Name())
	}
	if !tool.ReadOnly() {
		t.Fatal("ReadFileTool should be read-only")
	}

	// Create a temp file.
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	os.WriteFile(path, []byte("hello\nworld\nfoo\nbar\n"), 0644)

	// Read all.
	result, err := tool.Execute(map[string]any{"path": path})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "hello\nworld\nfoo\nbar\n" {
		t.Fatalf("unexpected result: %q", result)
	}

	// Read with offset and limit.
	result, err = tool.Execute(map[string]any{"path": path, "offset": 1, "limit": 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "world\nfoo\n" {
		t.Fatalf("unexpected result: %q", result)
	}
}

func TestWriteFileTool(t *testing.T) {
	tool := &WriteFileTool{}
	if tool.Name() != "write_file" {
		t.Fatalf("expected write_file, got %s", tool.Name())
	}
	if tool.ReadOnly() {
		t.Fatal("WriteFileTool should not be read-only")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "test.txt")

	result, err := tool.Execute(map[string]any{
		"path":    path,
		"content": "hello world",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty result")
	}

	// Verify file was written.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("file not created: %v", err)
	}
	if string(data) != "hello world" {
		t.Fatalf("unexpected content: %q", string(data))
	}
}

func TestEditFileTool(t *testing.T) {
	tool := &EditFileTool{}
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	os.WriteFile(path, []byte("hello world"), 0644)

	result, err := tool.Execute(map[string]any{
		"path":     path,
		"old_text": "world",
		"new_text": "golang",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty result")
	}

	data, _ := os.ReadFile(path)
	if string(data) != "hello golang" {
		t.Fatalf("unexpected content: %q", string(data))
	}
}

func TestShellExecTool(t *testing.T) {
	tool := &ShellExecTool{}

	// Simple command.
	result, err := tool.Execute(map[string]any{"command": "echo hello"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != "hello\n" {
		t.Fatalf("unexpected result: %q", result)
	}

	// Dangerous command should be blocked.
	_, err = tool.Execute(map[string]any{"command": "rm -rf /"})
	if err == nil {
		t.Fatal("expected error for dangerous command")
	}

	// Another dangerous pattern.
	_, err = tool.Execute(map[string]any{"command": "git push --force"})
	if err == nil {
		t.Fatal("expected error for git push --force")
	}
}
