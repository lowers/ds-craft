package skill

import (
	"fmt"
	"strings"
)

// Manager handles skill loading, matching, and execution.
type Manager struct {
	skills []*Skill
}

// NewManager creates a new skill manager and loads skills from disk.
func NewManager() (*Manager, error) {
	skills, err := LoadSkills()
	if err != nil {
		return nil, fmt.Errorf("load skills: %w", err)
	}
	return &Manager{skills: skills}, nil
}

// Skills returns all loaded skills.
func (m *Manager) Skills() []*Skill {
	return m.skills
}

// Match finds skills matching the given input.
func (m *Manager) Match(input string) []*Skill {
	return MatchSkills(m.skills, input)
}

// Reload reloads skills from disk.
func (m *Manager) Reload() error {
	skills, err := LoadSkills()
	if err != nil {
		return err
	}
	m.skills = skills
	return nil
}

// CreateSkill creates a new skill and saves it to disk.
func (m *Manager) CreateSkill(name, description, trigger string, steps []Step) error {
	skill := &Skill{
		Name:        name,
		Description: description,
		Trigger:     trigger,
		Steps:       steps,
	}
	if err := SaveSkill(skill); err != nil {
		return err
	}
	m.skills = append(m.skills, skill)
	return nil
}

// ListSkills returns a formatted string of all skills.
func (m *Manager) ListSkills() string {
	if len(m.skills) == 0 {
		return "No skills installed."
	}

	var sb strings.Builder
	sb.WriteString("Available skills:\n")
	for _, s := range m.skills {
		fmt.Fprintf(&sb, "  - %s: %s (triggers: %s)\n", s.Name, s.Description, s.Trigger)
	}
	return sb.String()
}

// SuggestSkillPrompt returns a prompt for the AI to suggest creating a skill.
func SuggestSkillPrompt(pattern string) string {
	return fmt.Sprintf(`I noticed you're doing something that could be automated with a Skill.

Pattern detected: %s

Would you like me to create a Skill for this? If yes, I'll generate the YAML definition.

A Skill looks like this:
` + "```yaml" + `
name: "my-skill"
description: "What this skill does"
trigger: "keyword1|keyword2"
steps:
  - tool: read_file
    args:
      path: "{{.target}}"
  - tool: write_file
    args:
      path: "{{.output}}"
      content: "{{.generated}}"
` + "```" + `

Reply with "yes" to create, or provide your own Skill definition.`, pattern)
}
