package tools

import "github.com/zhangli/ds-craft/internal/api"

// Confirmer decides whether a tool call should proceed.
type Confirmer interface {
	// Confirm returns true if the tool call should be executed.
	Confirm(call api.ToolCall) bool
}

// AutoConfirmer always approves. Used by YOLO and Plan modes.
type AutoConfirmer struct{}

func (c *AutoConfirmer) Confirm(call api.ToolCall) bool { return true }

// TUIConfirmer delegates confirmation to a callback (typically the TUI).
// The callback receives the tool name and arguments, and returns true to approve.
type TUIConfirmer struct {
	OnConfirm func(name string, args string) bool
}

func (c *TUIConfirmer) Confirm(call api.ToolCall) bool {
	return c.OnConfirm(call.Function.Name, call.Function.Arguments)
}
