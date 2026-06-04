package antilazy

import "regexp"

// Pattern represents a lazy coding pattern to detect.
type Pattern struct {
	Name        string
	Description string
	Regex       *regexp.Regexp
	Severity    Severity // how bad this pattern is
}

// Severity indicates how lazy a detected pattern is.
type Severity int

const (
	SeverityLow Severity = iota
	SeverityMedium
	SeverityHigh
	SeverityCritical
)

func (s Severity) String() string {
	switch s {
	case SeverityLow:
		return "low"
	case SeverityMedium:
		return "medium"
	case SeverityHigh:
		return "high"
	case SeverityCritical:
		return "critical"
	default:
		return "unknown"
	}
}

// Detection holds a single lazy pattern match.
type Detection struct {
	Pattern  *Pattern
	Line     int
	Match    string
}

// DefaultPatterns returns the built-in lazy pattern library.
func DefaultPatterns() []*Pattern {
	return []*Pattern{
		// === TODO / FIXME / HACK ===
		{
			Name:        "todo_comment",
			Description: "TODO/FIXME/HACK placeholder comment",
			Regex:       regexp.MustCompile(`(?i)\b(TODO|FIXME|HACK|XXX)\b`),
			Severity:    SeverityMedium,
		},

		// === Empty function bodies ===
		{
			Name:        "empty_go_func",
			Description: "Empty Go function body",
			Regex:       regexp.MustCompile(`func\s+(\([^)]*\)\s+)?\w+\([^)]*\)\s*[^{]*\{\s*\}`),
			Severity:    SeverityHigh,
		},
		{
			Name:        "empty_js_function",
			Description: "Empty JavaScript/TypeScript function body",
			Regex:       regexp.MustCompile(`(function\s+\w+\s*\([^)]*\)\s*\{\s*\}|=>\s*\{\s*\})`),
			Severity:    SeverityHigh,
		},
		{
			Name:        "empty_python_func",
			Description: "Empty Python function with only pass",
			Regex:       regexp.MustCompile(`def\s+\w+\s*\([^)]*\)\s*(->[^:]*)?:\s*(\n\s+)?pass\s*$`),
			Severity:    SeverityHigh,
		},

		// === NotImplementedError / panic not implemented ===
		{
			Name:        "not_implemented_error",
			Description: "Python NotImplementedError placeholder",
			Regex:       regexp.MustCompile(`raise\s+NotImplementedError`),
			Severity:    SeverityCritical,
		},
		{
			Name:        "panic_not_implemented",
			Description: "Go panic not implemented placeholder",
			Regex:       regexp.MustCompile(`panic\s*\(\s*"not\s+implemented"`),
			Severity:    SeverityCritical,
		},
		{
			Name:        "throw_not_implemented",
			Description: "JavaScript throw not implemented placeholder",
			Regex:       regexp.MustCompile(`throw\s+new\s+Error\s*\(\s*['"]not\s+implemented`),
			Severity:    SeverityCritical,
		},

		// === Placeholder returns ===
		{
			Name:        "return_nil_placeholder",
			Description: "Suspicious return nil (could be placeholder)",
			Regex:       regexp.MustCompile(`return\s+nil\s*$`),
			Severity:    SeverityLow,
		},
		{
			Name:        "return_none_placeholder",
			Description: "Suspicious return None (could be placeholder)",
			Regex:       regexp.MustCompile(`return\s+None\s*$`),
			Severity:    SeverityLow,
		},
		{
			Name:        "return_zero_placeholder",
			Description: "Suspicious return 0 (could be placeholder)",
			Regex:       regexp.MustCompile(`return\s+0\s*$`),
			Severity:    SeverityLow,
		},

		// === Ellipsis / pass ===
		{
			Name:        "ellipsis_comment",
			Description: "Ellipsis placeholder comment (...)",
			Regex:       regexp.MustCompile(`//\s*\.\.\.|#\s*\.\.\.`),
			Severity:    SeverityMedium,
		},
		{
			Name:        "pass_statement",
			Description: "Python pass statement (empty body)",
			Regex:       regexp.MustCompile(`^\s+pass\s*$`),
			Severity:    SeverityMedium,
		},

		// === Hardcoded test values ===
		{
			Name:        "hardcoded_test_value",
			Description: "Hardcoded test return value",
			Regex:       regexp.MustCompile(`return\s+["']test["']\s*$`),
			Severity:    SeverityHigh,
		},
		{
			Name:        "hardcoded_mock_value",
			Description: "Hardcoded mock/placeholder return",
			Regex:       regexp.MustCompile(`return\s+["']placeholder["']\s*$`),
			Severity:    SeverityHigh,
		},

		// === Incomplete implementations ===
		{
			Name:        "todo_return",
			Description: "Return statement with TODO",
			Regex:       regexp.MustCompile(`return.*//\s*TODO`),
			Severity:    SeverityHigh,
		},
		{
			Name:        "stub_implementation",
			Description: "Stub implementation marker",
			Regex:       regexp.MustCompile(`(?i)(stub|placeholder|dummy|fake)\s*(implementation|code|function|method)`),
			Severity:    SeverityHigh,
		},
	}
}
