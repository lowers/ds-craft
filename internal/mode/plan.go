package mode

import (
	"github.com/zhangli/ds-craft/internal/agent"
	"github.com/zhangli/ds-craft/internal/tools"
)

// PlanMode: read-only tools, Pro model, auto-confirm.
type PlanMode struct {
	model    string
	registry *tools.Registry
}

// NewPlanMode creates a Plan mode with read-only tools.
func NewPlanMode(model string, fullRegistry *tools.Registry) *PlanMode {
	return &PlanMode{model: model, registry: fullRegistry.FilterReadOnly()}
}

func (m *PlanMode) Name() string { return "plan" }

func (m *PlanMode) ConfigureLoop(loop *agent.Loop) {
	loop.SetModel(m.model)
	loop.SetRegistry(m.registry)
	loop.SetConfirmer(&tools.AutoConfirmer{})
}
