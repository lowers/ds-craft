package mode

import "github.com/zhangli/ds-craft/internal/agent"

// Mode configures the agent loop for a specific operating mode.
type Mode interface {
	// Name returns the mode identifier: "ask", "plan", "craft", "yolo".
	Name() string
	// ConfigureLoop sets up the Loop with the mode's model, tools, and confirmer.
	ConfigureLoop(loop *agent.Loop)
}

// Registry maps mode names to Mode implementations.
type Registry struct {
	modes map[string]Mode
	order []string
}

// NewRegistry creates an empty mode registry.
func NewRegistry() *Registry {
	return &Registry{modes: make(map[string]Mode)}
}

// Register adds a mode.
func (r *Registry) Register(m Mode) {
	name := m.Name()
	if _, exists := r.modes[name]; !exists {
		r.order = append(r.order, name)
	}
	r.modes[name] = m
}

// Get returns a mode by name.
func (r *Registry) Get(name string) (Mode, bool) {
	m, ok := r.modes[name]
	return m, ok
}

// Names returns all registered mode names.
func (r *Registry) Names() []string {
	return append([]string{}, r.order...)
}
