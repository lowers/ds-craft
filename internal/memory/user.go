package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// UserMemory stores user-specific preferences and patterns.
type UserMemory struct {
	Preferences map[string]string `yaml:"preferences"`
	Patterns    []UserPattern     `yaml:"patterns"`
	Commands    []FrequentCommand `yaml:"commands"`
	UpdatedAt   time.Time         `yaml:"updated_at"`
}

// UserPattern records a user's coding pattern or preference.
type UserPattern struct {
	Pattern   string    `yaml:"pattern"`
	Context   string    `yaml:"context"`
	Frequency int       `yaml:"frequency"`
	LastSeen  time.Time `yaml:"last_seen"`
}

// FrequentCommand records a frequently used command.
type FrequentCommand struct {
	Command   string    `yaml:"command"`
	Count     int       `yaml:"count"`
	LastUsed  time.Time `yaml:"last_used"`
}

// userMemoryPath returns the path to the user memory file.
func userMemoryPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".ds-craft", "user.yaml")
	}
	return filepath.Join(home, ".ds-craft", "user.yaml")
}

// LoadUserMemory loads user memory from disk.
func LoadUserMemory() (*UserMemory, error) {
	path := userMemoryPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &UserMemory{
				Preferences: make(map[string]string),
				UpdatedAt:   time.Now(),
			}, nil
		}
		return nil, fmt.Errorf("read user memory: %w", err)
	}

	var mem UserMemory
	if err := yaml.Unmarshal(data, &mem); err != nil {
		return nil, fmt.Errorf("parse user memory: %w", err)
	}
	if mem.Preferences == nil {
		mem.Preferences = make(map[string]string)
	}
	return &mem, nil
}

// Save writes the user memory to disk.
func (m *UserMemory) Save() error {
	path := userMemoryPath()
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create memory dir: %w", err)
	}

	m.UpdatedAt = time.Now()
	data, err := yaml.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshal user memory: %w", err)
	}
	return os.WriteFile(path, data, 0600)
}

// SetPreference sets a user preference.
func (m *UserMemory) SetPreference(key, value string) {
	m.Preferences[key] = value
}

// GetPreference gets a user preference.
func (m *UserMemory) GetPreference(key string) string {
	return m.Preferences[key]
}

// RecordPattern records or updates a coding pattern.
func (m *UserMemory) RecordPattern(pattern, context string) {
	for i, p := range m.Patterns {
		if p.Pattern == pattern {
			m.Patterns[i].Frequency++
			m.Patterns[i].LastSeen = time.Now()
			return
		}
	}
	m.Patterns = append(m.Patterns, UserPattern{
		Pattern:   pattern,
		Context:   context,
		Frequency: 1,
		LastSeen:  time.Now(),
	})
}

// RecordCommand records or updates a command usage.
func (m *UserMemory) RecordCommand(command string) {
	for i, c := range m.Commands {
		if c.Command == command {
			m.Commands[i].Count++
			m.Commands[i].LastUsed = time.Now()
			return
		}
	}
	m.Commands = append(m.Commands, FrequentCommand{
		Command:  command,
		Count:    1,
		LastUsed: time.Now(),
	})
}

// Context returns the user memory as a context string for the system prompt.
func (m *UserMemory) Context() string {
	var sb strings.Builder

	if len(m.Preferences) > 0 {
		sb.WriteString("## User Preferences\n")
		for k, v := range m.Preferences {
			fmt.Fprintf(&sb, "- %s: %s\n", k, v)
		}
		sb.WriteString("\n")
	}

	// Include top patterns
	if len(m.Patterns) > 0 {
		sb.WriteString("## Frequent Patterns\n")
		count := 0
		for _, p := range m.Patterns {
			if count >= 5 {
				break
			}
			fmt.Fprintf(&sb, "- %s (used %d times)\n", p.Pattern, p.Frequency)
			count++
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
