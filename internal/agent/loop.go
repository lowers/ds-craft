package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/zhangli/ds-craft/internal/antilazy"
	"github.com/zhangli/ds-craft/internal/api"
	"github.com/zhangli/ds-craft/internal/memory"
	"github.com/zhangli/ds-craft/internal/skill"
	"github.com/zhangli/ds-craft/internal/token"
	"github.com/zhangli/ds-craft/internal/tools"
	"github.com/zhangli/ds-craft/internal/worker"
)

// EventHandler receives agent events for TUI integration.
type EventHandler interface {
	OnContent(chunk string)
	OnReasoning(chunk string)
	OnToolCallStart(call api.ToolCall)
	OnToolCallResult(call api.ToolCall, result string)
	OnDone()
	OnError(err error)
}

// Loop manages the conversation loop with tool calling.
// It acts as the Foreman: receives user messages, calls the API,
// handles tool calls, and loops until the model produces a final response.
type Loop struct {
	client     *api.Client
	registry   *tools.Registry
	confirmer  tools.Confirmer
	model      string
	systemMsg  string
	history    []api.Message
	handler    EventHandler
	enforcer   *antilazy.Enforcer
	lang       string // language for correction prompts ("zh" or "en")
	maxWorkers int    // max parallel tool executions (0 = sequential)

	// Memory system
	compressor    *memory.Compressor
	projectMemory *memory.ProjectMemory
	userMemory    *memory.UserMemory

	// Skill system
	skillManager *skill.Manager

	// Token system
	tokenCounter *token.Counter
	truncator    *token.Truncator
	pruner       *token.Pruner
}

// NewLoop creates a new agent loop.
func NewLoop(
	client *api.Client,
	registry *tools.Registry,
	confirmer tools.Confirmer,
	model string,
	systemMsg string,
	handler EventHandler,
) *Loop {
	return &Loop{
		client:    client,
		registry:  registry,
		confirmer: confirmer,
		model:     model,
		systemMsg: systemMsg,
		handler:   handler,
	}
}

// SetModel changes the model used for subsequent requests.
func (l *Loop) SetModel(model string) {
	l.model = model
}

// SetRegistry changes the tool registry (used by modes to filter tools).
func (l *Loop) SetRegistry(r *tools.Registry) {
	l.registry = r
}

// SetConfirmer changes the confirmer (used by modes to set confirmation behavior).
func (l *Loop) SetConfirmer(c tools.Confirmer) {
	l.confirmer = c
}

// SetEnforcer sets the anti-lazy enforcer.
func (l *Loop) SetEnforcer(e *antilazy.Enforcer) {
	l.enforcer = e
}

// SetLanguage sets the language for correction prompts.
func (l *Loop) SetLanguage(lang string) {
	l.lang = lang
}

// SetMaxWorkers sets the maximum number of parallel tool executions.
func (l *Loop) SetMaxWorkers(n int) {
	l.maxWorkers = n
}

// SetCompressor sets the context compressor.
func (l *Loop) SetCompressor(c *memory.Compressor) {
	l.compressor = c
}

// SetProjectMemory sets the project memory.
func (l *Loop) SetProjectMemory(m *memory.ProjectMemory) {
	l.projectMemory = m
}

// SetUserMemory sets the user memory.
func (l *Loop) SetUserMemory(m *memory.UserMemory) {
	l.userMemory = m
}

// SetSkillManager sets the skill manager.
func (l *Loop) SetSkillManager(m *skill.Manager) {
	l.skillManager = m
}

// SetTokenCounter sets the token counter.
func (l *Loop) SetTokenCounter(c *token.Counter) {
	l.tokenCounter = c
}

// SetTruncator sets the tool result truncator.
func (l *Loop) SetTruncator(t *token.Truncator) {
	l.truncator = t
}

// SetPruner sets the history pruner.
func (l *Loop) SetPruner(p *token.Pruner) {
	l.pruner = p
}

// SetHandler replaces the event handler (used by benchmark).
func (l *Loop) SetHandler(h EventHandler) {
	l.handler = h
}

// TokenUsage returns the current token usage statistics.
func (l *Loop) TokenUsage() token.Usage {
	if l.tokenCounter == nil {
		return token.Usage{}
	}
	return l.tokenCounter.Usage()
}

// Reset clears conversation history (for new sessions).
func (l *Loop) Reset() {
	l.history = nil
}

// Run processes a single user turn. It sends the message, handles tool calls
// in a loop until the model produces a final text response (or an error).
func (l *Loop) Run(ctx context.Context, userMessage string) error {
	// Check for skill matches
	if l.skillManager != nil {
		matched := l.skillManager.Match(userMessage)
		if len(matched) > 0 {
			// Notify about matched skills
			var names []string
			for _, s := range matched {
				names = append(names, s.Name)
			}
			l.handler.OnContent(fmt.Sprintf("\n[Skills matched: %s]\n", strings.Join(names, ", ")))
		}
	}

	// Check if context compression is needed
	if l.compressor != nil && l.compressor.ShouldCompress(l.history) {
		oldMessages, recentMessages := l.compressor.Compress(l.history)
		if len(oldMessages) > 0 {
			// Build summary prompt (for future use with API call)
			_ = memory.BuildSummaryPrompt(oldMessages)

			// For now, just keep recent messages with a note
			// In a full implementation, we'd call the API to generate a summary
			l.history = memory.BuildCompressedHistory(
				fmt.Sprintf("[Previous conversation compressed. %d messages summarized.]", len(oldMessages)),
				recentMessages,
			)
			l.handler.OnContent("\n[Context compressed: old conversation summarized]\n")
		}
	}

	// Record command in user memory
	if l.userMemory != nil {
		l.userMemory.RecordCommand(userMessage)
	}

	// Append user message to history.
	l.history = append(l.history, api.Message{Role: "user", Content: userMessage})

	for {
		// Build request.
		req := api.ChatRequest{
			Model:    l.model,
			Messages: l.buildMessages(),
			Tools:    l.registry.Definitions(),
		}

		// Stream response.
		events, err := l.client.ChatStream(ctx, req)
		if err != nil {
			l.handler.OnError(err)
			return err
		}

		// Accumulate response.
		var content strings.Builder
		var toolCalls []api.ToolCall
		for evt := range events {
			if evt.Error != nil {
				l.handler.OnError(evt.Error)
				return evt.Error
			}
			if evt.Done {
				break
			}
			if evt.Content != "" {
				content.WriteString(evt.Content)
				l.handler.OnContent(evt.Content)
			}
			if evt.ReasoningContent != "" {
				l.handler.OnReasoning(evt.ReasoningContent)
			}
			if len(evt.ToolCalls) > 0 {
				toolCalls = evt.ToolCalls
			}
		}

		// Append assistant message to history.
		assistantMsg := api.Message{
			Role:      "assistant",
			Content:   content.String(),
			ToolCalls: toolCalls,
		}
		l.history = append(l.history, assistantMsg)

		// If no tool calls, check for lazy patterns before finishing.
		if len(toolCalls) == 0 {
			if l.enforcer != nil {
				check := l.enforcer.Check(content.String(), l.lang)
				if check.NeedsCorrection {
					// Inject correction prompt and retry
					l.handler.OnContent("\n\n" + check.CorrectionMsg + "\n\n")
					l.history = append(l.history, api.Message{
						Role:    "user",
						Content: check.CorrectionMsg,
					})
					continue // loop back to retry
				}
			}
			l.handler.OnDone()
			return nil
		}

		// Execute tool calls (parallel if multiple and maxWorkers > 1).
		if len(toolCalls) > 1 && l.maxWorkers > 1 {
			l.executeToolCallsParallel(ctx, toolCalls)
		} else {
			l.executeToolCallsSequential(ctx, toolCalls)
		}

		// Loop back — send updated history with tool results.
	}
}

// buildMessages prepends the system message to the conversation history
// and applies token optimization (pruning, truncation).
func (l *Loop) buildMessages() []api.Message {
	msgs := make([]api.Message, 0, 1+len(l.history))
	msgs = append(msgs, api.Message{Role: "system", Content: l.systemMsg})

	// Apply pruning if configured
	history := l.history
	if l.pruner != nil && l.truncator != nil {
		history = l.pruner.PruneHistory(history, l.truncator)
	}

	msgs = append(msgs, history...)

	// Update token counter
	if l.tokenCounter != nil {
		l.tokenCounter.Update(msgs)
	}

	return msgs
}

// executeToolCallsSequential executes tool calls one by one.
func (l *Loop) executeToolCallsSequential(ctx context.Context, toolCalls []api.ToolCall) {
	for _, tc := range toolCalls {
		l.handler.OnToolCallStart(tc)

		tool, ok := l.registry.Get(tc.Function.Name)
		if !ok {
			errMsg := fmt.Sprintf("Error: unknown tool %q", tc.Function.Name)
			l.history = append(l.history, api.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    errMsg,
			})
			l.handler.OnToolCallResult(tc, errMsg)
			continue
		}

		// Check confirmation.
		if l.confirmer != nil && !l.confirmer.Confirm(tc) {
			rejected := "Tool call rejected by user."
			l.history = append(l.history, api.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    rejected,
			})
			l.handler.OnToolCallResult(tc, rejected)
			continue
		}

		// Parse arguments.
		var args map[string]any
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err != nil {
			errMsg := fmt.Sprintf("Error: invalid arguments: %v", err)
			l.history = append(l.history, api.Message{
				Role:       "tool",
				ToolCallID: tc.ID,
				Content:    errMsg,
			})
			l.handler.OnToolCallResult(tc, errMsg)
			continue
		}

		// Execute.
		result, err := tool.Execute(args)
		if err != nil {
			result = fmt.Sprintf("Error: %v", err)
		}

		// Truncate result if needed.
		if l.truncator != nil {
			result = l.truncator.TruncateResult(result, tc.Function.Name)
		}

		// Append tool result to history.
		l.history = append(l.history, api.Message{
			Role:       "tool",
			ToolCallID: tc.ID,
			Content:    result,
		})
		l.handler.OnToolCallResult(tc, result)
		l.recordFileChange(tc, result)
	}
}

// executeToolCallsParallel executes multiple tool calls concurrently.
func (l *Loop) executeToolCallsParallel(ctx context.Context, toolCalls []api.ToolCall) {
	// Notify TUI about all tool calls
	for _, tc := range toolCalls {
		l.handler.OnToolCallStart(tc)
	}

	// Build ToolCallWithID list
	calls := make([]tools.ToolCallWithID, len(toolCalls))
	for i, tc := range toolCalls {
		calls[i] = tools.ToolCallWithID{ID: tc.ID, Call: tc}
	}

	// Execute in parallel
	results := worker.ExecuteParallel(ctx, l.registry, calls, l.maxWorkers)

	// Append results to history in order
	for i, result := range results {
		tc := toolCalls[i]
		output := result.Output
		if result.Err != nil {
			output = fmt.Sprintf("Error: %v", result.Err)
		}

		// Truncate result if needed.
		if l.truncator != nil {
			output = l.truncator.TruncateResult(output, tc.Function.Name)
		}

		l.history = append(l.history, api.Message{
			Role:       "tool",
			ToolCallID: tc.ID,
			Content:    output,
		})
		l.handler.OnToolCallResult(tc, output)
		l.recordFileChange(tc, output)
	}
}

// recordFileChange records file operations in project memory.
func (l *Loop) recordFileChange(tc api.ToolCall, result string) {
	if l.projectMemory == nil {
		return
	}
	switch tc.Function.Name {
	case "write_file":
		var args map[string]any
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err == nil {
			if path, ok := args["path"].(string); ok {
				l.projectMemory.AddFileChange(path, "write", "file written by AI")
			}
		}
	case "edit_file":
		var args map[string]any
		if err := json.Unmarshal([]byte(tc.Function.Arguments), &args); err == nil {
			if path, ok := args["path"].(string); ok {
				l.projectMemory.AddFileChange(path, "edit", "file edited by AI")
			}
		}
	}
}
