package skill

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"gopkg.in/yaml.v3"
)

// Skill represents a reusable workflow that can be triggered by keywords.
type Skill struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Trigger     string            `yaml:"trigger"` // pipe-separated keywords: "写测试|generate test"
	Steps       []Step            `yaml:"steps"`
	Variables   map[string]string `yaml:"variables,omitempty"` // default variables
}

// Step represents a single step in a skill workflow.
type Step struct {
	Tool string            `yaml:"tool"`
	Args map[string]string `yaml:"args"`
}

// Match checks if the input text matches any of the skill's triggers.
func (s *Skill) Match(input string) bool {
	input = strings.ToLower(input)
	triggers := strings.Split(s.Trigger, "|")
	for _, t := range triggers {
		if strings.Contains(input, strings.ToLower(strings.TrimSpace(t))) {
			return true
		}
	}
	return false
}

// ExecuteTemplate renders the args with the given variables.
func (s *Skill) ExecuteTemplate(variables map[string]string) ([]Step, error) {
	// Merge default variables with provided ones
	vars := make(map[string]string)
	for k, v := range s.Variables {
		vars[k] = v
	}
	for k, v := range variables {
		vars[k] = v
	}

	var result []Step
	for _, step := range s.Steps {
		renderedArgs := make(map[string]string)
		for k, v := range step.Args {
			tmpl, err := template.New("").Parse(v)
			if err != nil {
				return nil, fmt.Errorf("parse template %q: %w", v, err)
			}
			var buf bytes.Buffer
			if err := tmpl.Execute(&buf, vars); err != nil {
				return nil, fmt.Errorf("execute template %q: %w", v, err)
			}
			renderedArgs[k] = buf.String()
		}
		result = append(result, Step{
			Tool: step.Tool,
			Args: renderedArgs,
		})
	}
	return result, nil
}

// skillsDir returns the path to the skills directory.
func skillsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".ds-craft", "skills")
	}
	return filepath.Join(home, ".ds-craft", "skills")
}

// LoadSkills loads all skills from the skills directory.
func LoadSkills() ([]*Skill, error) {
	dir := skillsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read skills dir: %w", err)
	}

	var skills []*Skill
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var skill Skill
		if err := yaml.Unmarshal(data, &skill); err != nil {
			continue
		}
		if skill.Name != "" {
			skills = append(skills, &skill)
		}
	}
	return skills, nil
}

// SaveSkill writes a skill to the skills directory.
func SaveSkill(skill *Skill) error {
	dir := skillsDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create skills dir: %w", err)
	}

	filename := strings.ReplaceAll(skill.Name, " ", "-") + ".yaml"
	path := filepath.Join(dir, filename)

	data, err := yaml.Marshal(skill)
	if err != nil {
		return fmt.Errorf("marshal skill: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

// MatchSkills returns skills that match the given input.
func MatchSkills(skills []*Skill, input string) []*Skill {
	var matched []*Skill
	for _, s := range skills {
		if s.Match(input) {
			matched = append(matched, s)
		}
	}
	return matched
}
