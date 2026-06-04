package mode

import (
	"github.com/zhangli/ds-craft/internal/agent"
	"github.com/zhangli/ds-craft/internal/tools"
)

// AskMode: no tools, Flash model, pure Q&A.
type AskMode struct {
	model string
}

// NewAskMode creates an Ask mode with the given Flash model name.
func NewAskMode(model string) *AskMode {
	return &AskMode{model: model}
}

func (m *AskMode) Name() string { return "ask" }

func (m *AskMode) ConfigureLoop(loop *agent.Loop) {
	loop.SetModel(m.model)
	loop.SetRegistry(tools.NewRegistry()) // empty registry — no tools
	loop.SetConfirmer(nil)
}
