package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/zhangli/ds-craft/internal/tools"
)

// Result holds the outcome of a single task execution.
type Result struct {
	TaskID string
	Output string
	Err    error
}

// Pool manages a set of worker goroutines for parallel task execution.
type Pool struct {
	maxWorkers int
	registry   *tools.Registry
	taskQueue  chan *Task
	results    chan Result
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
}

// NewPool creates a worker pool with the given concurrency limit.
func NewPool(maxWorkers int, registry *tools.Registry) *Pool {
	if maxWorkers <= 0 {
		maxWorkers = 4
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Pool{
		maxWorkers: maxWorkers,
		registry:   registry,
		taskQueue:  make(chan *Task, maxWorkers*2),
		results:    make(chan Result, maxWorkers*2),
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start launches the worker goroutines.
func (p *Pool) Start() {
	for i := 0; i < p.maxWorkers; i++ {
		p.wg.Add(1)
		go p.worker(i)
	}
}

// Stop gracefully shuts down the pool.
func (p *Pool) Stop() {
	p.cancel()
	close(p.taskQueue)
	p.wg.Wait()
	close(p.results)
}

// Submit adds a task to the queue. Returns false if the pool is shutting down.
func (p *Pool) Submit(task *Task) bool {
	select {
	case p.taskQueue <- task:
		return true
	case <-p.ctx.Done():
		return false
	}
}

// Results returns the results channel.
func (p *Pool) Results() <-chan Result {
	return p.results
}

// worker is the main loop for a single worker goroutine.
func (p *Pool) worker(id int) {
	defer p.wg.Done()

	for {
		select {
		case task, ok := <-p.taskQueue:
			if !ok {
				return // channel closed
			}
			p.executeTask(task)
		case <-p.ctx.Done():
			return
		}
	}
}

func (p *Pool) executeTask(task *Task) {
	task.Start()

	tool, ok := p.registry.Get(task.Call.Function.Name)
	if !ok {
		task.SetResult("", fmt.Errorf("unknown tool: %s", task.Call.Function.Name))
		p.results <- Result{
			TaskID: task.ID,
			Output: "",
			Err:    fmt.Errorf("unknown tool: %s", task.Call.Function.Name),
		}
		return
	}

	// Parse arguments
	var args map[string]any
	if err := json.Unmarshal([]byte(task.Call.Function.Arguments), &args); err != nil {
		task.SetResult("", fmt.Errorf("invalid arguments: %w", err))
		p.results <- Result{
			TaskID: task.ID,
			Output: "",
			Err:    fmt.Errorf("invalid arguments: %w", err),
		}
		return
	}

	// Execute
	output, err := tool.Execute(args)
	task.SetResult(output, err)

	p.results <- Result{
		TaskID: task.ID,
		Output: output,
		Err:    err,
	}
}

// ExecuteParallel runs multiple tool calls in parallel and returns results in order.
// This is a convenience function for the common case.
func ExecuteParallel(ctx context.Context, registry *tools.Registry, calls []tools.ToolCallWithID, maxWorkers int) []Result {
	type indexedResult struct {
		index  int
		result Result
	}

	results := make([]Result, len(calls))
	if len(calls) == 0 {
		return results
	}

	// For single call, execute directly (no pool overhead)
	if len(calls) == 1 {
		tool, ok := registry.Get(calls[0].Call.Function.Name)
		if !ok {
			results[0] = Result{
				TaskID: calls[0].ID,
				Err:    fmt.Errorf("unknown tool: %s", calls[0].Call.Function.Name),
			}
			return results
		}

		var args map[string]any
		if err := json.Unmarshal([]byte(calls[0].Call.Function.Arguments), &args); err != nil {
			results[0] = Result{
				TaskID: calls[0].ID,
				Err:    fmt.Errorf("invalid arguments: %w", err),
			}
			return results
		}

		output, err := tool.Execute(args)
		results[0] = Result{
			TaskID: calls[0].ID,
			Output: output,
			Err:    err,
		}
		return results
	}

	// Multiple calls: use goroutines
	if maxWorkers <= 0 {
		maxWorkers = len(calls)
	}
	if maxWorkers > 8 {
		maxWorkers = 8
	}

	resultCh := make(chan indexedResult, len(calls))
	sem := make(chan struct{}, maxWorkers)

	for i, call := range calls {
		go func(idx int, c tools.ToolCallWithID) {
			sem <- struct{}{}        // acquire
			defer func() { <-sem }() // release

			tool, ok := registry.Get(c.Call.Function.Name)
			if !ok {
				resultCh <- indexedResult{
					index: idx,
					result: Result{
						TaskID: c.ID,
						Err:    fmt.Errorf("unknown tool: %s", c.Call.Function.Name),
					},
				}
				return
			}

			var args map[string]any
			if err := json.Unmarshal([]byte(c.Call.Function.Arguments), &args); err != nil {
				resultCh <- indexedResult{
					index: idx,
					result: Result{
						TaskID: c.ID,
						Err:    fmt.Errorf("invalid arguments: %w", err),
					},
				}
				return
			}

			output, err := tool.Execute(args)
			resultCh <- indexedResult{
				index: idx,
				result: Result{
					TaskID: c.ID,
					Output: output,
					Err:    err,
				},
			}
		}(i, call)
	}

	// Collect results
	for range calls {
		ir := <-resultCh
		results[ir.index] = ir.result
	}

	return results
}
