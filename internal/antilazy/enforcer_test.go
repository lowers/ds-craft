package antilazy

import (
	"testing"
)

func TestEnforcerCheckClean(t *testing.T) {
	detector := NewDetector(nil)
	enforcer := NewEnforcer(detector, nil, 3)

	code := `func main() {
	fmt.Println("hello world")
}`

	result := enforcer.Check(code, "en")
	if result.NeedsCorrection {
		t.Error("Check should not need correction for clean code")
	}
	if result.RetryCount != 0 {
		t.Errorf("RetryCount = %d, want 0", result.RetryCount)
	}
}

func TestEnforcerCheckLazy(t *testing.T) {
	detector := NewDetector(nil)
	enforcer := NewEnforcer(detector, nil, 3)

	code := `func ProcessData() {
	// TODO: implement this
}`

	result := enforcer.Check(code, "en")
	if !result.NeedsCorrection {
		t.Error("Check should need correction for lazy code")
	}
	if result.RetryCount != 1 {
		t.Errorf("RetryCount = %d, want 1", result.RetryCount)
	}
	if result.CorrectionMsg == "" {
		t.Error("CorrectionMsg should not be empty")
	}
}

func TestEnforcerMaxRetries(t *testing.T) {
	detector := NewDetector(nil)
	enforcer := NewEnforcer(detector, nil, 2)

	code := `// TODO: implement`

	// First retry
	result := enforcer.Check(code, "en")
	if !result.NeedsCorrection {
		t.Error("First check should need correction")
	}

	// Second retry
	result = enforcer.Check(code, "en")
	if !result.NeedsCorrection {
		t.Error("Second check should need correction")
	}

	// Third attempt should not retry (max reached)
	result = enforcer.Check(code, "en")
	if result.NeedsCorrection {
		t.Error("Third check should not need correction (max retries reached)")
	}
}

func TestEnforcerReset(t *testing.T) {
	detector := NewDetector(nil)
	enforcer := NewEnforcer(detector, nil, 2)

	code := `// TODO: implement`

	enforcer.Check(code, "en")
	enforcer.Check(code, "en")

	if enforcer.RetryCount() != 2 {
		t.Errorf("RetryCount = %d, want 2", enforcer.RetryCount())
	}

	enforcer.Reset()

	if enforcer.RetryCount() != 0 {
		t.Errorf("After reset, RetryCount = %d, want 0", enforcer.RetryCount())
	}
}

func TestEnforcerChinesePrompt(t *testing.T) {
	detector := NewDetector(nil)
	enforcer := NewEnforcer(detector, nil, 3)

	code := `// TODO: implement`

	result := enforcer.Check(code, "zh")
	if !result.NeedsCorrection {
		t.Error("Check should need correction")
	}
	if result.CorrectionMsg == "" {
		t.Error("CorrectionMsg should not be empty")
	}
	// Check that Chinese prompt is used
	if len(result.CorrectionMsg) > 0 {
		// Chinese prompt should contain Chinese characters
		hasChinese := false
		for _, r := range result.CorrectionMsg {
			if r >= 0x4e00 && r <= 0x9fff {
				hasChinese = true
				break
			}
		}
		if !hasChinese {
			t.Error("Chinese prompt should contain Chinese characters")
		}
	}
}

func TestEnforcerSeverityFilter(t *testing.T) {
	detector := NewDetector(nil)
	enforcer := NewEnforcer(detector, nil, 3)

	// Low severity patterns should not trigger correction
	code := `return nil`

	result := enforcer.Check(code, "en")
	if result.NeedsCorrection {
		t.Error("Low severity patterns should not trigger correction")
	}
}
