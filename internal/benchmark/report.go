package benchmark

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Report generates benchmark reports.
type Report struct {
	Summary Summary
	Model   string
	Mode    string
}

// NewReport creates a new report from benchmark results.
func NewReport(summary Summary, model, mode string) *Report {
	return &Report{
		Summary: summary,
		Model:   model,
		Mode:    mode,
	}
}

// Markdown generates a Markdown report.
func (r *Report) Markdown() string {
	var sb strings.Builder

	sb.WriteString("# DS-Craft Benchmark Report\n\n")
	sb.WriteString(fmt.Sprintf("**Date:** %s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("**Model:** %s\n", r.Model))
	sb.WriteString(fmt.Sprintf("**Mode:** %s\n\n", r.Mode))

	// Summary
	sb.WriteString("## Summary\n\n")
	sb.WriteString(fmt.Sprintf("| Metric | Value |\n"))
	sb.WriteString(fmt.Sprintf("|--------|-------|\n"))
	sb.WriteString(fmt.Sprintf("| Total Tests | %d |\n", r.Summary.TotalTests))
	sb.WriteString(fmt.Sprintf("| Passed | %d |\n", r.Summary.PassedTests))
	sb.WriteString(fmt.Sprintf("| Failed | %d |\n", r.Summary.FailedTests))
	sb.WriteString(fmt.Sprintf("| Pass Rate | %.1f%% |\n", r.passRate()))
	sb.WriteString(fmt.Sprintf("| Total Duration | %s |\n", r.Summary.TotalDuration.Round(time.Millisecond)))
	sb.WriteString(fmt.Sprintf("| Avg Duration | %s |\n", r.Summary.AvgDuration.Round(time.Millisecond)))
	sb.WriteString(fmt.Sprintf("| Total Tokens | %d |\n", r.Summary.TotalTokens))
	sb.WriteString(fmt.Sprintf("| Avg Tokens | %d |\n\n", r.Summary.AvgTokens))

	// Results table
	sb.WriteString("## Results\n\n")
	sb.WriteString("| Test | Status | Duration | Tokens | Tools |\n")
	sb.WriteString("|------|--------|----------|--------|-------|\n")

	for _, result := range r.Summary.Results {
		status := "✅"
		if !result.Success {
			status = "❌"
		}
		tools := strings.Join(result.ToolsCalled, ", ")
		if tools == "" {
			tools = "-"
		}
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %d | %s |\n",
			result.TestCase.Name,
			status,
			result.Duration.Round(time.Millisecond),
			result.TokenUsage.TotalTokens,
			tools,
		))
	}

	// Failed tests details
	if r.Summary.FailedTests > 0 {
		sb.WriteString("\n## Failed Tests\n\n")
		for _, result := range r.Summary.Results {
			if !result.Success {
				sb.WriteString(fmt.Sprintf("### %s\n\n", result.TestCase.Name))
				sb.WriteString(fmt.Sprintf("**Input:** %s\n\n", result.TestCase.Input))
				sb.WriteString(fmt.Sprintf("**Error:** %s\n\n", result.Error))
				if result.Response != "" {
					sb.WriteString(fmt.Sprintf("**Response:**\n```\n%s\n```\n\n", truncateString(result.Response, 500)))
				}
			}
		}
	}

	return sb.String()
}

// CompareMarkdown generates a comparison report between multiple runs.
func CompareMarkdown(reports []*Report) string {
	var sb strings.Builder

	sb.WriteString("# DS-Craft Benchmark Comparison\n\n")
	sb.WriteString(fmt.Sprintf("**Date:** %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	// Comparison table
	sb.WriteString("## Comparison\n\n")
	sb.WriteString("| Model | Mode | Tests | Pass Rate | Avg Duration | Avg Tokens |\n")
	sb.WriteString("|-------|------|-------|-----------|--------------|------------|\n")

	for _, r := range reports {
		sb.WriteString(fmt.Sprintf("| %s | %s | %d | %.1f%% | %s | %d |\n",
			r.Model,
			r.Mode,
			r.Summary.TotalTests,
			r.passRate(),
			r.Summary.AvgDuration.Round(time.Millisecond),
			r.Summary.AvgTokens,
		))
	}

	// Per-test comparison
	sb.WriteString("\n## Per-Test Comparison\n\n")
	sb.WriteString("| Test |")
	for _, r := range reports {
		sb.WriteString(fmt.Sprintf(" %s/%s |", r.Model, r.Mode))
	}
	sb.WriteString("\n|------|")
	for range reports {
		sb.WriteString("--------|")
	}
	sb.WriteString("\n")

	// Get all test names
	testNames := make(map[string]bool)
	for _, r := range reports {
		for _, result := range r.Summary.Results {
			testNames[result.TestCase.Name] = true
		}
	}

	for name := range testNames {
		sb.WriteString(fmt.Sprintf("| %s |", name))
		for _, r := range reports {
			for _, result := range r.Summary.Results {
				if result.TestCase.Name == name {
					if result.Success {
						sb.WriteString(fmt.Sprintf(" ✅ %s |", result.Duration.Round(time.Millisecond)))
					} else {
						sb.WriteString(" ❌ |")
					}
					break
				}
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func (r *Report) passRate() float64 {
	if r.Summary.TotalTests == 0 {
		return 0
	}
	return float64(r.Summary.PassedTests) / float64(r.Summary.TotalTests) * 100
}

// SaveReport saves a report to a file.
func SaveReport(report *Report, dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir: %w", err)
	}

	filename := fmt.Sprintf("benchmark_%s_%s_%s.md",
		report.Model,
		report.Mode,
		time.Now().Format("20060102_150405"),
	)
	path := filepath.Join(dir, filename)

	return os.WriteFile(path, []byte(report.Markdown()), 0644)
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
