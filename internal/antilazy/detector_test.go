package antilazy

import (
	"testing"
)

func TestDetectorTodoComment(t *testing.T) {
	detector := NewDetector(nil)

	tests := []struct {
		name     string
		code     string
		expected bool
	}{
		{"todo comment", "// TODO: implement this", true},
		{"fixme comment", "# FIXME: broken", true},
		{"hack comment", "// HACK: workaround", true},
		{"normal comment", "// Normal comment", false},
		{"code", "fmt.Println(\"hello\")", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detections := detector.Scan(tt.code)
			// Check specifically for todo_comment pattern
			found := false
			for _, d := range detections {
				if d.Pattern.Name == "todo_comment" {
					found = true
					break
				}
			}
			if found != tt.expected {
				t.Errorf("Scan(%q) todo_comment found=%v, want %v", tt.code, found, tt.expected)
			}
		})
	}
}

func TestDetectorEmptyFunction(t *testing.T) {
	detector := NewDetector(nil)

	tests := []struct {
		name     string
		code     string
		expected bool
	}{
		{"go empty func", "func main() {}", true},
		{"go method receiver", "func (s *Server) Start() {}", true},
		{"js function", "function test() {}", true},
		{"js arrow fn", "const fn = () => {}", true},
		{"python pass", "def foo(): pass", true},
		{"go func with body", "func main() {\n\tfmt.Println(\"hello\")\n}", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detections := detector.Scan(tt.code)
			// Check specifically for empty function patterns
			found := false
			for _, d := range detections {
				if d.Pattern.Name == "empty_go_func" ||
					d.Pattern.Name == "empty_js_function" ||
					d.Pattern.Name == "empty_python_func" {
					found = true
					break
				}
			}
			if found != tt.expected {
				t.Errorf("Scan(%q) empty_func found=%v, want %v", tt.code, found, tt.expected)
			}
		})
	}
}

func TestDetectorNotImplemented(t *testing.T) {
	detector := NewDetector(nil)

	tests := []struct {
		name     string
		code     string
		expected bool
	}{
		{"python NotImplementedError", "raise NotImplementedError", true},
		{"go panic", `panic("not implemented")`, true},
		{"js throw", `throw new Error("not implemented")`, true},
		{"normal return", "fmt.Println(\"hello\")", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detections := detector.Scan(tt.code)
			// Check specifically for not_implemented patterns
			found := false
			for _, d := range detections {
				if d.Pattern.Name == "not_implemented_error" ||
					d.Pattern.Name == "panic_not_implemented" ||
					d.Pattern.Name == "throw_not_implemented" {
					found = true
					break
				}
			}
			if found != tt.expected {
				t.Errorf("Scan(%q) not_implemented found=%v, want %v", tt.code, found, tt.expected)
			}
		})
	}
}

func TestDetectorPassStatement(t *testing.T) {
	detector := NewDetector(nil)

	tests := []struct {
		name     string
		code     string
		expected bool
	}{
		{"indented pass", "    pass", true},
		{"tabbed pass", "\tpass", true},
		{"code", "print('hello')", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detections := detector.Scan(tt.code)
			found := false
			for _, d := range detections {
				if d.Pattern.Name == "pass_statement" {
					found = true
					break
				}
			}
			if found != tt.expected {
				t.Errorf("Scan(%q) pass_statement found=%v, want %v", tt.code, found, tt.expected)
			}
		})
	}
}

func TestDetectorEllipsis(t *testing.T) {
	detector := NewDetector(nil)

	tests := []struct {
		name     string
		code     string
		expected bool
	}{
		{"go ellipsis", "// ... rest of implementation", true},
		{"python ellipsis", "# ...", true},
		{"normal comment", "// normal comment", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			detections := detector.Scan(tt.code)
			found := false
			for _, d := range detections {
				if d.Pattern.Name == "ellipsis_comment" {
					found = true
					break
				}
			}
			if found != tt.expected {
				t.Errorf("Scan(%q) ellipsis found=%v, want %v", tt.code, found, tt.expected)
			}
		})
	}
}

func TestWorstSeverity(t *testing.T) {
	tests := []struct {
		detections []Detection
		expected   Severity
	}{
		{nil, Severity(-1)},
		{[]Detection{}, Severity(-1)},
		{[]Detection{
			{Pattern: &Pattern{Severity: SeverityLow}},
			{Pattern: &Pattern{Severity: SeverityMedium}},
		}, SeverityMedium},
		{[]Detection{
			{Pattern: &Pattern{Severity: SeverityLow}},
			{Pattern: &Pattern{Severity: SeverityCritical}},
		}, SeverityCritical},
	}

	for _, tt := range tests {
		result := WorstSeverity(tt.detections)
		if result != tt.expected {
			t.Errorf("WorstSeverity(%v) = %v, want %v", tt.detections, result, tt.expected)
		}
	}
}

func TestHasCritical(t *testing.T) {
	tests := []struct {
		detections []Detection
		expected   bool
	}{
		{nil, false},
		{[]Detection{}, false},
		{[]Detection{
			{Pattern: &Pattern{Severity: SeverityLow}},
		}, false},
		{[]Detection{
			{Pattern: &Pattern{Severity: SeverityCritical}},
		}, true},
	}

	for _, tt := range tests {
		result := HasCritical(tt.detections)
		if result != tt.expected {
			t.Errorf("HasCritical(%v) = %v, want %v", tt.detections, result, tt.expected)
		}
	}
}
