package worker

import (
	"sync"
	"time"

	"github.com/zhangli/ds-craft/internal/api"
)

// Status represents the current state of a task.
type Status int

const (
	StatusPending Status = iota
	StatusRunning
	StatusCompleted
	StatusFailed
	StatusCancelled
)

func (s Status) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusRunning:
		return "running"
	case StatusCompleted:
		return "completed"
	case StatusFailed:
		return "failed"
	case StatusCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

// Task represents a unit of work to be executed by a worker.
type Task struct {
	ID       string
	Call     api.ToolCall // the tool call to execute
	Priority int          // higher = more important

	mu      sync.Mutex
	status  Status
	result  string
	err     error
	started time.Time
	ended   time.Time
}

// NewTask creates a new task from a tool call.
func NewTask(id string, call api.ToolCall) *Task {
	return &Task{
		ID:     id,
		Call:   call,
		status: StatusPending,
	}
}

// Status returns the current task status.
func (t *Task) Status() Status {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.status
}

// SetStatus updates the task status.
func (t *Task) SetStatus(s Status) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.status = s
}

// Result returns the execution result and error.
func (t *Task) Result() (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.result, t.err
}

// SetResult stores the execution result.
func (t *Task) SetResult(result string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.result = result
	t.err = err
	if err != nil {
		t.status = StatusFailed
	} else {
		t.status = StatusCompleted
	}
	t.ended = time.Now()
}

// Start marks the task as running.
func (t *Task) Start() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.status = StatusRunning
	t.started = time.Now()
}

// Duration returns how long the task took to execute.
func (t *Task) Duration() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.started.IsZero() {
		return 0
	}
	if t.ended.IsZero() {
		return time.Since(t.started)
	}
	return t.ended.Sub(t.started)
}
