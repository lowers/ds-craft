package mode

import (
	"github.com/zhangli/ds-craft/internal/agent"
	"github.com/zhangli/ds-craft/internal/tools"
)

// YOLOMode: all tools, Pro model, auto-approve (safety blocklist in ShellExecTool).
type YOLOMode struct {
	model    string
	registry *tools.Registry
}

// NewYOLOMode creates a YOLO mode with all tools and auto-confirmation.
func NewYOLOMode(model string, registry *tools.Registry) *YOLOMode {
	return &YOLOMode{model: model, registry: registry}
}

func (m *YOLOMode) Name() string { return "yolo" }

func (m *YOLOMode) ConfigureLoop(loop *agent.Loop) {
	loop.SetModel(m.model)
	loop.SetRegistry(m.registry)
	loop.SetConfirmer(&tools.AutoConfirmer{})
}
