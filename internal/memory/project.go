package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ProjectMemory stores project-specific knowledge and decisions.
type ProjectMemory struct {
	Root        string            `yaml:"-"`
	Architecture []Decision       `yaml:"architecture"`
	CodeStyle   map[string]string `yaml:"code_style"`
	FileHistory []FileChange      `yaml:"file_history"`
	Notes       []Note            `yaml:"notes"`
	UpdatedAt   time.Time         `yaml:"updated_at"`
}

// Decision records an architectural decision.
type Decision struct {
	Title     string    `yaml:"title"`
	Reason    string    `yaml:"reason"`
	Decision  string    `yaml:"decision"`
	Timestamp time.Time `yaml:"timestamp"`
}

// FileChange records a significant file modification.
type FileChange struct {
	Path      string    `yaml:"path"`
	Action    string    `yaml:"action"` // create, modify, delete
	Reason    string    `yaml:"reason"`
	Timestamp time.Time `yaml:"timestamp"`
}

// Note stores a general note about the project.
type Note struct {
	Content   string    `yaml:"content"`
	Category  string    `yaml:"category"` // bug, feature, todo, convention
	Timestamp time.Time `yaml:"timestamp"`
}

// memoryPath returns the path to the project memory file.
func memoryPath(projectRoot string) string {
	return filepath.Join(projectRoot, ".ds-craft", "memory", "project.yaml")
}

// LoadProjectMemory loads project memory from disk.
func LoadProjectMemory(projectRoot string) (*ProjectMemory, error) {
	path := memoryPath(projectRoot)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &ProjectMemory{
				Root:       projectRoot,
				CodeStyle:  make(map[string]string),
				UpdatedAt:  time.Now(),
			}, nil
		}
		return nil, fmt.Errorf("read project memory: %w", err)
	}

	var mem ProjectMemory
	if err := yaml.Unmarshal(data, &mem); err != nil {
		return nil, fmt.Errorf("parse project memory: %w", err)
	}
	mem.Root = projectRoot
	if mem.CodeStyle == nil {
		mem.CodeStyle = make(map[string]string)
	}
	return &mem, nil
}

// Save writes the project memory to disk.
func (m *ProjectMemory) Save() error {
	path := memoryPath(m.Root)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create memory dir: %w", err)
	}

	m.UpdatedAt = time.Now()
	data, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshal project memory: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

// AddDecision records an architectural decision.
func (m *ProjectMemory) AddDecision(title, reason, decision string) {
	m.Architecture = append(m.Architecture, Decision{
		Title:     title,
		Reason:    reason,
		Decision:  decision,
		Timestamp: time.Now(),
	})
}

// AddFileChange records a file modification.
func (m *ProjectMemory) AddFileChange(path, action, reason string) {
	m.FileHistory = append(m.FileHistory, FileChange{
		Path:      path,
		Action:    action,
		Reason:    reason,
		Timestamp: time.Now(),
	})
	// Keep only last 100 changes
	if len(m.FileHistory) > 100 {
		m.FileHistory = m.FileHistory[len(m.FileHistory)-100:]
	}
}

// AddNote adds a general note.
func (m *ProjectMemory) AddNote(content, category string) {
	m.Notes = append(m.Notes, Note{
		Content:   content,
		Category:  category,
		Timestamp: time.Now(),
	})
}

// Context returns the project memory as a context string for the system prompt.
func (m *ProjectMemory) Context() string {
	var sb strings.Builder

	if len(m.Architecture) > 0 {
		sb.WriteString("## Architecture Decisions\n")
		for _, d := range m.Architecture {
			fmt.Fprintf(&sb, "- **%s**: %s (Reason: %s)\n", d.Title, d.Decision, d.Reason)
		}
		sb.WriteString("\n")
	}

	if len(m.CodeStyle) > 0 {
		sb.WriteString("## Code Style\n")
		for k, v := range m.CodeStyle {
			fmt.Fprintf(&sb, "- %s: %s\n", k, v)
		}
		sb.WriteString("\n")
	}

	if len(m.Notes) > 0 {
		sb.WriteString("## Project Notes\n")
		for _, n := range m.Notes {
			fmt.Fprintf(&sb, "- [%s] %s\n", n.Category, n.Content)
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
