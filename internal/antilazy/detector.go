package antilazy

import (
	"fmt"
	"strings"
)

// Detector scans code content for lazy patterns.
type Detector struct {
	patterns []*Pattern
}

// NewDetector creates a detector with the given patterns.
// If patterns is nil, DefaultPatterns() are used.
func NewDetector(patterns []*Pattern) *Detector {
	if patterns == nil {
		patterns = DefaultPatterns()
	}
	return &Detector{patterns: patterns}
}

// Scan checks the content for lazy patterns and returns all detections.
func (d *Detector) Scan(content string) []Detection {
	lines := strings.Split(content, "\n")
	var detections []Detection

	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		for _, p := range d.patterns {
			if p.Regex.MatchString(line) {
				detections = append(detections, Detection{
					Pattern: p,
					Line:    i + 1, // 1-based line numbers
					Match:   strings.TrimSpace(line),
				})
			}
		}
	}

	return detections
}

// WorstSeverity returns the highest severity among detections.
// Returns -1 if no detections.
func WorstSeverity(detections []Detection) Severity {
	worst := Severity(-1)
	for _, d := range detections {
		if d.Pattern.Severity > worst {
			worst = d.Pattern.Severity
		}
	}
	return worst
}

// HasCritical returns true if any detection has critical severity.
func HasCritical(detections []Detection) bool {
	for _, d := range detections {
		if d.Pattern.Severity == SeverityCritical {
			return true
		}
	}
	return false
}

// Summary returns a human-readable summary of detections.
func Summary(detections []Detection) string {
	if len(detections) == 0 {
		return "no lazy patterns detected"
	}

	var sb strings.Builder
	sb.WriteString("detected lazy patterns:\n")
	for _, d := range detections {
		fmt.Fprintf(&sb, "  [%s] %s (line %d): %s\n",
			d.Pattern.Severity.String(),
			d.Pattern.Description,
			d.Line,
			d.Match,
		)
	}

	return sb.String()
}
