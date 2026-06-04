package tools

import "github.com/zhangli/ds-craft/internal/api"

// ToolCallWithID pairs a tool call with its unique ID for parallel execution.
type ToolCallWithID struct {
	ID   string
	Call api.ToolCall
}

// Tool is the interface every tool implements.
type Tool interface {
	// Name returns the function name (e.g., "read_file").
	Name() string
	// Definition returns the API Tool schema sent to DeepSeek.
	Definition() api.Tool
	// Execute runs the tool with parsed JSON arguments. Returns result string or error.
	Execute(args map[string]any) (string, error)
}

// ReadOnlyTool is implemented by tools that only read data and never modify state.
type ReadOnlyTool interface {
	Tool
	ReadOnly() bool
}

// Registry holds all registered tools.
type Registry struct {
	tools map[string]Tool
	order []string // preserves registration order
}

// NewRegistry creates an empty tool registry.
func NewRegistry() *Registry {
	return &Registry{tools: make(map[string]Tool)}
}

// Register adds a tool to the registry.
func (r *Registry) Register(t Tool) {
	name := t.Name()
	if _, exists := r.tools[name]; !exists {
		r.order = append(r.order, name)
	}
	r.tools[name] = t
}

// Get returns a tool by name.
func (r *Registry) Get(name string) (Tool, bool) {
	t, ok := r.tools[name]
	return t, ok
}

// Definitions returns API Tool schemas for all registered tools.
func (r *Registry) Definitions() []api.Tool {
	defs := make([]api.Tool, 0, len(r.order))
	for _, name := range r.order {
		defs = append(defs, r.tools[name].Definition())
	}
	return defs
}

// DefinitionsReadOnly returns API Tool schemas for read-only tools only.
func (r *Registry) DefinitionsReadOnly() []api.Tool {
	defs := make([]api.Tool, 0, len(r.order))
	for _, name := range r.order {
		if ro, ok := r.tools[name].(ReadOnlyTool); ok && ro.ReadOnly() {
			defs = append(defs, r.tools[name].Definition())
		}
	}
	return defs
}

// FilterReadOnly returns a new Registry containing only read-only tools.
func (r *Registry) FilterReadOnly() *Registry {
	filtered := NewRegistry()
	for _, name := range r.order {
		if ro, ok := r.tools[name].(ReadOnlyTool); ok && ro.ReadOnly() {
			filtered.Register(r.tools[name])
		}
	}
	return filtered
}
