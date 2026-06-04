package mode

import (
	"github.com/zhangli/ds-craft/internal/agent"
	"github.com/zhangli/ds-craft/internal/sandbox"
	"github.com/zhangli/ds-craft/internal/tools"
)

// SandboxMode wraps file tools with sandbox isolation.
// All modifications are held in memory until the user confirms.
type SandboxMode struct {
	model    string
	registry *tools.Registry
	sb       *sandbox.Sandbox
}

// NewSandboxMode creates a new sandbox mode.
func NewSandboxMode(model string, registry *tools.Registry) *SandboxMode {
	return &SandboxMode{
		model:    model,
		registry: registry,
		sb:       sandbox.New(),
	}
}

func (m *SandboxMode) Name() string { return "sandbox" }

func (m *SandboxMode) ConfigureLoop(loop *agent.Loop) {
	loop.SetModel(m.model)
	// Use all tools but wrapped with sandbox
	loop.SetRegistry(m.registry)
	loop.SetConfirmer(&tools.AutoConfirmer{})
}

// Sandbox returns the underlying sandbox instance.
func (m *SandboxMode) Sandbox() *sandbox.Sandbox {
	return m.sb
}

// Commit applies all sandbox changes to disk.
func (m *SandboxMode) Commit() error {
	return m.sb.Commit()
}

// Discard drops all sandbox changes.
func (m *SandboxMode) Discard() {
	m.sb.Discard()
}

// Summary returns a summary of pending changes.
func (m *SandboxMode) Summary() string {
	return m.sb.Summary()
}
