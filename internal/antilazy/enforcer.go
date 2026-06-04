package antilazy

import (
	"fmt"
	"strings"
)

// Enforcer detects lazy patterns in model responses and generates correction prompts.
type Enforcer struct {
	detector   *Detector
	verifier   *Verifier
	maxRetries int
	retryCount int
}

// NewEnforcer creates an enforcer with the given detector and verifier.
// maxRetries is the maximum number of correction attempts per task.
func NewEnforcer(detector *Detector, verifier *Verifier, maxRetries int) *Enforcer {
	if maxRetries <= 0 {
		maxRetries = 3
	}
	return &Enforcer{
		detector:   detector,
		verifier:   verifier,
		maxRetries: maxRetries,
	}
}

// CheckResult is the outcome of an enforcer check.
type CheckResult struct {
	NeedsCorrection bool
	CorrectionMsg   string // prompt to send back to the model
	Detections      []Detection
	RetryCount      int
	MaxRetries      int
}

// Check analyzes model output and returns whether correction is needed.
// content is the model's text response (not tool calls).
func (e *Enforcer) Check(content string, lang string) CheckResult {
	// Don't retry if we've hit the limit
	if e.retryCount >= e.maxRetries {
		return CheckResult{
			NeedsCorrection: false,
			RetryCount:      e.retryCount,
			MaxRetries:      e.maxRetries,
		}
	}

	detections := e.detector.Scan(content)
	if len(detections) == 0 {
		return CheckResult{
			NeedsCorrection: false,
			RetryCount:      e.retryCount,
			MaxRetries:      e.maxRetries,
		}
	}

	// Only trigger correction for medium+ severity
	var significant []Detection
	for _, d := range detections {
		if d.Pattern.Severity >= SeverityMedium {
			significant = append(significant, d)
		}
	}

	if len(significant) == 0 {
		return CheckResult{
			NeedsCorrection: false,
			Detections:      detections,
			RetryCount:      e.retryCount,
			MaxRetries:      e.maxRetries,
		}
	}

	e.retryCount++

	correction := e.buildCorrectionPrompt(significant, lang)

	return CheckResult{
		NeedsCorrection: true,
		CorrectionMsg:   correction,
		Detections:      significant,
		RetryCount:      e.retryCount,
		MaxRetries:      e.maxRetries,
	}
}

// Reset resets the retry counter for a new task.
func (e *Enforcer) Reset() {
	e.retryCount = 0
}

// RetryCount returns the current retry count.
func (e *Enforcer) RetryCount() int {
	return e.retryCount
}

func (e *Enforcer) buildCorrectionPrompt(detections []Detection, lang string) string {
	var sb strings.Builder

	if lang == "zh" {
		sb.WriteString("⚠️ 检测到偷懒模式，请修正以下问题：\n\n")
		for _, d := range detections {
			fmt.Fprintf(&sb, "- 第 %d 行: %s\n  代码: %s\n", d.Line, d.Pattern.Description, d.Match)
		}
		sb.WriteString("\n请完整实现所有函数，不要使用占位符、TODO 或空函数体。")
		sb.WriteString(fmt.Sprintf("\n(重试 %d/%d)", e.retryCount, e.maxRetries))
	} else {
		sb.WriteString("⚠️ Lazy patterns detected. Please fix:\n\n")
		for _, d := range detections {
			fmt.Fprintf(&sb, "- Line %d: %s\n  Code: %s\n", d.Line, d.Pattern.Description, d.Match)
		}
		sb.WriteString("\nPlease implement all functions completely — no placeholders, TODOs, or empty bodies.")
		sb.WriteString(fmt.Sprintf("\n(retry %d/%d)", e.retryCount, e.maxRetries))
	}

	return sb.String()
}
