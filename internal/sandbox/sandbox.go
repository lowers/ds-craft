package sandbox

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ChangeType describes what kind of file change was made.
type ChangeType int

const (
	ChangeCreate ChangeType = iota
	ChangeModify
	ChangeDelete
)

func (c ChangeType) String() string {
	switch c {
	case ChangeCreate:
		return "create"
	case ChangeModify:
		return "modify"
	case ChangeDelete:
		return "delete"
	default:
		return "unknown"
	}
}

// Change represents a single file modification in the sandbox.
type Change struct {
	Path     string
	Type     ChangeType
	OldContent string // original content (empty for create)
	NewContent string // new content (empty for delete)
}

// Diff returns a unified diff representation of the change.
func (c *Change) Diff() string {
	switch c.Type {
	case ChangeCreate:
		return fmt.Sprintf("--- /dev/null\n+++ %s\n@@ -0,0 +%d @@\n%s",
			c.Path, countLines(c.NewContent), prefixLines(c.NewContent, "+"))
	case ChangeDelete:
		return fmt.Sprintf("--- %s\n+++ /dev/null\n@@ -%d +0 @@\n%s",
			c.Path, countLines(c.OldContent), prefixLines(c.OldContent, "-"))
	case ChangeModify:
		return fmt.Sprintf("--- %s\n+++ %s\n%s", c.Path, c.Path, simpleDiff(c.OldContent, c.NewContent))
	default:
		return ""
	}
}

// Sandbox provides an isolated environment for file operations.
// Changes are tracked in memory and can be committed or discarded.
type Sandbox struct {
	changes map[string]*Change
}

// New creates a new empty sandbox.
func New() *Sandbox {
	return &Sandbox{
		changes: make(map[string]*Change),
	}
}

// ReadFile reads a file, preferring sandbox changes over disk.
func (s *Sandbox) ReadFile(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	// Check sandbox first
	if change, ok := s.changes[abs]; ok {
		if change.Type == ChangeDelete {
			return "", fmt.Errorf("file deleted in sandbox: %s", path)
		}
		return change.NewContent, nil
	}

	// Fall back to disk
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteFile records a file write in the sandbox.
func (s *Sandbox) WriteFile(path string, content string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	// Check if file exists on disk
	var oldContent string
	data, err := os.ReadFile(abs)
	if err == nil {
		oldContent = string(data)
	} else if !os.IsNotExist(err) {
		return err
	}

	// Determine change type
	changeType := ChangeCreate
	if oldContent != "" {
		changeType = ChangeModify
	}

	s.changes[abs] = &Change{
		Path:       abs,
		Type:       changeType,
		OldContent: oldContent,
		NewContent: content,
	}

	return nil
}

// DeleteFile records a file deletion in the sandbox.
func (s *Sandbox) DeleteFile(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	// Read current content
	data, err := os.ReadFile(abs)
	if err != nil {
		if os.IsNotExist(err) {
			// File doesn't exist, check sandbox
			if change, ok := s.changes[abs]; ok && change.Type == ChangeCreate {
				// Was created in sandbox, just remove
				delete(s.changes, abs)
				return nil
			}
			return fmt.Errorf("file does not exist: %s", path)
		}
		return err
	}

	s.changes[abs] = &Change{
		Path:       abs,
		Type:       ChangeDelete,
		OldContent: string(data),
	}

	return nil
}

// EditFile records a text replacement in the sandbox.
func (s *Sandbox) EditFile(path, oldText, newText string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}

	// Get current content (sandbox or disk)
	content, err := s.ReadFile(abs)
	if err != nil {
		return err
	}

	// Perform replacement
	idx := strings.Index(content, oldText)
	if idx == -1 {
		return fmt.Errorf("old_text not found in %s", path)
	}

	updated := content[:idx] + newText + content[idx+len(oldText):]
	return s.WriteFile(abs, updated)
}

// Changes returns all recorded changes.
func (s *Sandbox) Changes() []*Change {
	changes := make([]*Change, 0, len(s.changes))
	for _, c := range s.changes {
		changes = append(changes, c)
	}
	return changes
}

// HasChanges returns true if there are any pending changes.
func (s *Sandbox) HasChanges() bool {
	return len(s.changes) > 0
}

// Commit writes all sandbox changes to disk.
func (s *Sandbox) Commit() error {
	for _, change := range s.changes {
		switch change.Type {
		case ChangeCreate, ChangeModify:
			dir := filepath.Dir(change.Path)
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("create dir %s: %w", dir, err)
			}
			if err := os.WriteFile(change.Path, []byte(change.NewContent), 0644); err != nil {
				return fmt.Errorf("write %s: %w", change.Path, err)
			}
		case ChangeDelete:
			if err := os.Remove(change.Path); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("delete %s: %w", change.Path, err)
			}
		}
	}
	s.changes = make(map[string]*Change)
	return nil
}

// Discard drops all pending changes.
func (s *Sandbox) Discard() {
	s.changes = make(map[string]*Change)
}

// Summary returns a human-readable summary of all changes.
func (s *Sandbox) Summary() string {
	if len(s.changes) == 0 {
		return "no changes"
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "%d pending change(s):\n", len(s.changes))
	for _, c := range s.changes {
		switch c.Type {
		case ChangeCreate:
			fmt.Fprintf(&sb, "  + create %s (%d bytes)\n", c.Path, len(c.NewContent))
		case ChangeModify:
			fmt.Fprintf(&sb, "  ~ modify %s (%d -> %d bytes)\n", c.Path, len(c.OldContent), len(c.NewContent))
		case ChangeDelete:
			fmt.Fprintf(&sb, "  - delete %s\n", c.Path)
		}
	}
	return sb.String()
}

// DiffAll returns a unified diff of all changes.
func (s *Sandbox) DiffAll() string {
	var sb strings.Builder
	for _, c := range s.changes {
		sb.WriteString(c.Diff())
		sb.WriteString("\n")
	}
	return sb.String()
}

// countLines counts the number of lines in a string.
func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(s, "\n") + 1
}

// prefixLines adds a prefix to each line.
func prefixLines(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

// simpleDiff generates a basic diff between old and new content.
func simpleDiff(old, new string) string {
	oldLines := strings.Split(old, "\n")
	newLines := strings.Split(new, "\n")

	var sb strings.Builder
	// Simple approach: show removed then added lines
	sb.WriteString(fmt.Sprintf("@@ -%d +%d @@\n", len(oldLines), len(newLines)))
	for _, line := range oldLines {
		sb.WriteString("-" + line + "\n")
	}
	for _, line := range newLines {
		sb.WriteString("+" + line + "\n")
	}
	return sb.String()
}
