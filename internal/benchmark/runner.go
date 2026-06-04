package benchmark

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zhangli/ds-craft/internal/agent"
	"github.com/zhangli/ds-craft/internal/api"
)

// Result holds the outcome of a single benchmark test case.
type Result struct {
	TestCase    TestCase
	Success     bool
	Response    string
	Error       string
	Duration    time.Duration
	TokenUsage  TokenUsage
	ToolsCalled []string
}

// TokenUsage tracks token consumption for a test case.
type TokenUsage struct {
	PromptTokens  int
	CompletionTokens int
	TotalTokens  int
}

// Summary holds aggregated benchmark results.
type Summary struct {
	TotalTests    int
	PassedTests   int
	FailedTests   int
	TotalDuration time.Duration
	AvgDuration   time.Duration
	TotalTokens   int
	AvgTokens     int
	Results       []Result
}

// Runner executes benchmark test cases.
type Runner struct {
	loop    *agent.Loop
	handler *benchHandler
}

// NewRunner creates a new benchmark runner.
func NewRunner(loop *agent.Loop) *Runner {
	return &Runner{
		loop: loop,
	}
}

// RunSuite executes all test cases in a suite.
func (r *Runner) RunSuite(ctx context.Context, suite *Suite) Summary {
	return r.RunWithFilter(ctx, suite, nil)
}

// RunWithFilter executes test cases matching the filter (nil = all).
func (r *Runner) RunWithFilter(ctx context.Context, suite *Suite, filter func(TestCase) bool) Summary {
	var results []Result
	summary := Summary{
		TotalTests: len(suite.Tests),
	}

	for _, tc := range suite.Tests {
		if filter != nil && !filter(tc) {
			summary.TotalTests--
			continue
		}

		result := r.RunTestCase(ctx, tc)
		results = append(results, result)

		if result.Success {
			summary.PassedTests++
		} else {
			summary.FailedTests++
		}

		summary.TotalDuration += result.Duration
		summary.TotalTokens += result.TokenUsage.TotalTokens
	}

	summary.Results = results
	if len(results) > 0 {
		summary.AvgDuration = summary.TotalDuration / time.Duration(len(results))
		summary.AvgTokens = summary.TotalTokens / len(results)
	}

	return summary
}

// RunTestCase executes a single test case.
func (r *Runner) RunTestCase(ctx context.Context, tc TestCase) Result {
	start := time.Now()

	result := Result{
		TestCase: tc,
	}

	// Create a fresh handler for this test
	handler := &benchHandler{}
	r.loop.SetHandler(handler)

	// Run the test
	err := r.loop.Run(ctx, tc.Input)
	if err != nil {
		result.Success = false
		result.Error = err.Error()
		result.Duration = time.Since(start)
		return result
	}

	result.Response = handler.content
	result.Duration = time.Since(start)
	result.ToolsCalled = handler.toolsCalled

	// Check expected output
	if tc.ExpectedOutput != "" {
		if !strings.Contains(result.Response, tc.ExpectedOutput) {
			result.Success = false
			result.Error = fmt.Sprintf("expected output %q not found", tc.ExpectedOutput)
			return result
		}
	}

	// Check expected tools
	if len(tc.ExpectedTools) > 0 {
		for _, expected := range tc.ExpectedTools {
			found := false
			for _, called := range result.ToolsCalled {
				if called == expected {
					found = true
					break
				}
			}
			if !found {
				result.Success = false
				result.Error = fmt.Sprintf("expected tool %q not called", expected)
				return result
			}
		}
	}

	result.Success = true
	return result
}

// benchHandler collects benchmark data from agent events.
type benchHandler struct {
	content      string
	toolsCalled  []string
	reasoning    string
}

func (h *benchHandler) OnContent(chunk string) {
	h.content += chunk
}

func (h *benchHandler) OnReasoning(chunk string) {
	h.reasoning += chunk
}

func (h *benchHandler) OnToolCallStart(call api.ToolCall) {
	h.toolsCalled = append(h.toolsCalled, call.Function.Name)
}

func (h *benchHandler) OnToolCallResult(call api.ToolCall, result string) {
	// No-op for benchmark
}

func (h *benchHandler) OnDone() {
	// No-op for benchmark
}

func (h *benchHandler) OnError(err error) {
	// No-op for benchmark
}
