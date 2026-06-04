package agent

import "strings"

// Router decides which model to use based on message complexity.
type Router struct {
	foreman string // Pro model name (complex tasks)
	worker  string // Flash model name (simple tasks)
}

// NewRouter creates a router with the given model names.
func NewRouter(foreman, worker string) *Router {
	return &Router{foreman: foreman, worker: worker}
}

// Route returns the model name for a given user message.
// Phase 1: simple heuristic. Phase 3: Flash-based classifier.
func (r *Router) Route(message string) string {
	msg := strings.TrimSpace(message)
	// Short questions (< 50 chars, ends with ?) → Flash
	if len(msg) < 50 && strings.HasSuffix(msg, "?") {
		return r.worker
	}
	return r.foreman
}
