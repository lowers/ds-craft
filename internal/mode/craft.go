package mode

import (
	"github.com/zhangli/ds-craft/internal/agent"
	"github.com/zhangli/ds-craft/internal/tools"
)

// CraftMode: all tools, Pro model, per-call confirmation.
type CraftMode struct {
	model    string
	registry *tools.Registry
	confirmer tools.Confirmer
}

// NewCraftMode creates a Craft mode with all tools and a TUI confirmer.
func NewCraftMode(model string, registry *tools.Registry, confirmer tools.Confirmer) *CraftMode {
	return &CraftMode{model: model, registry: registry, confirmer: confirmer}
}

func (m *CraftMode) Name() string { return "craft" }

func (m *CraftMode) ConfigureLoop(loop *agent.Loop) {
	loop.SetModel(m.model)
	loop.SetRegistry(m.registry)
	loop.SetConfirmer(m.confirmer)
}
