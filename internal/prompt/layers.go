package prompt

// Layer represents one layer of the three-layer prompt system.
type Layer struct {
	Name    string // "system", "project", "task"
	Content string
	Mutable bool // true if this layer changes during conversation
}

// ThreeLayer holds the assembled three-layer prompt.
// For Prefix Cache optimization, System and Project are combined into
// a single system message that never changes during the session.
type ThreeLayer struct {
	System  Layer // Immutable: role, rules, tool definitions text
	Project Layer // Semi-mutable: project structure, tech stack, conventions
	Task    Layer // Mutable: current task context (Phase 4 will enhance)
}
