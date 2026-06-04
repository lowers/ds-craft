package benchmark

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// TestCase represents a single benchmark test case.
type TestCase struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Input       string   `yaml:"input"`
	// ExpectedOutput is a substring that should appear in the response.
	ExpectedOutput string `yaml:"expected_output,omitempty"`
	// ExpectedTools are tool names that should be called.
	ExpectedTools []string `yaml:"expected_tools,omitempty"`
	// MaxTokens is the maximum tokens allowed for this test.
	MaxTokens int `yaml:"max_tokens,omitempty"`
	// Tags for filtering (e.g., "coding", "reasoning", "tool-use").
	Tags []string `yaml:"tags,omitempty"`
}

// Suite is a collection of benchmark test cases.
type Suite struct {
	Name        string     `yaml:"name"`
	Description string     `yaml:"description"`
	Tests       []TestCase `yaml:"tests"`
}

// LoadSuite loads a test suite from a YAML file.
func LoadSuite(path string) (*Suite, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read suite file: %w", err)
	}

	var suite Suite
	if err := yaml.Unmarshal(data, &suite); err != nil {
		return nil, fmt.Errorf("parse suite file: %w", err)
	}
	return &suite, nil
}

// SaveSuite writes a test suite to a YAML file.
func SaveSuite(suite *Suite, path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	data, err := yaml.Marshal(suite)
	if err != nil {
		return fmt.Errorf("marshal suite: %w", err)
	}
	return os.WriteFile(path, data, 0644)
}

// FilterByTag returns test cases matching the given tag.
func (s *Suite) FilterByTag(tag string) []TestCase {
	var result []TestCase
	for _, tc := range s.Tests {
		for _, t := range tc.Tags {
			if t == tag {
				result = append(result, tc)
				break
			}
		}
	}
	return result
}

// DefaultSuite returns a built-in test suite for basic benchmarking.
func DefaultSuite() *Suite {
	return &Suite{
		Name:        "default",
		Description: "Default benchmark suite for DS-Craft",
		Tests: []TestCase{
			{
				Name:        "simple-question",
				Description: "Simple factual question",
				Input:       "What is the capital of France?",
				Tags:        []string{"reasoning"},
			},
			{
				Name:        "read-file",
				Description: "Read a file and describe its contents",
				Input:       "Read the file go.mod and tell me what Go version is used.",
				ExpectedTools: []string{"read_file"},
				Tags:        []string{"tool-use"},
			},
			{
				Name:        "write-function",
				Description: "Write a simple Go function",
				Input:       "Write a Go function that calculates the factorial of a number.",
				ExpectedTools: []string{"write_file"},
				Tags:        []string{"coding", "tool-use"},
			},
			{
				Name:        "fix-bug",
				Description: "Fix a bug in existing code",
				Input:       "Find and fix any bugs in the main.go file.",
				ExpectedTools: []string{"read_file", "edit_file"},
				Tags:        []string{"coding", "tool-use"},
			},
			{
				Name:        "explain-code",
				Description: "Explain what a code file does",
				Input:       "Explain what the internal/agent/loop.go file does in 3 sentences.",
				ExpectedTools: []string{"read_file"},
				Tags:        []string{"reasoning", "tool-use"},
			},
		},
	}
}

// SuitesDir returns the default directory for benchmark suites.
func SuitesDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".ds-craft", "benchmarks")
	}
	return filepath.Join(home, ".ds-craft", "benchmarks")
}

// LoadAllSuites loads all suite files from the benchmarks directory.
func LoadAllSuites() ([]*Suite, error) {
	dir := SuitesDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Suite{DefaultSuite()}, nil
		}
		return nil, fmt.Errorf("read benchmarks dir: %w", err)
	}

	var suites []*Suite
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".yaml" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		suite, err := LoadSuite(path)
		if err != nil {
			continue
		}
		suites = append(suites, suite)
	}

	// Always include default suite
	if len(suites) == 0 {
		suites = append(suites, DefaultSuite())
	}
	return suites, nil
}
