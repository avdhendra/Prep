package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)





// Task represents a unit of work the pool can execute.
type Task interface {
	// Process should respect ctx (cancellation / deadline).
	Process(ctx context.Context) error
	// Name returns a short identifier for logging/metrics.
	Name() string
}

// EmailTask is a demo "send an email" task.
type EmailTask struct {
	Email       string
	Subject     string
	MessageBody string
}

func (t *EmailTask) Name() string { return "EmailTask(" + t.Email + ")" }

func (t *EmailTask) Process(ctx context.Context) error {
	fmt.Printf("→ sending email to %s (sub: %q)\n", t.Email, t.Subject)
	// Simulate work; always check cancellation.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(2 * time.Second):
		return nil
	}
}

// ImageTask is a demo "process image" task.
type ImageTask struct {
	ImageURL string
}

func (t *ImageTask) Name() string { return "ImageTask(" + t.ImageURL + ")" }

func (t *ImageTask) Process(ctx context.Context) error {
	fmt.Printf("→ processing image %s\n", t.ImageURL)
	// Simulate work; always check cancellation.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
		return nil
	}
}



// WorkerPool runs Tasks with a fixed number of worker goroutines.
type WorkerPool struct {
	// Inputs
	Tasks       []Task
	Concurrency int // if <= 0, defaults to 1
	QueueSize   int // if <= 0, defaults to len(Tasks)

	
	OnStart func(task Task, workerID int)
	OnDone  func(task Task)
	OnError func(error)
}


func (wp *WorkerPool) Run(ctx context.Context) error {
	if len(wp.Tasks) == 0 {
		return nil
	}

	workers := wp.concurrency()
	queueCap := wp.queueSize()

	jobs := make(chan Task, queueCap)
	var wg sync.WaitGroup

	// Start workers
	wg.Add(workers)
	for id := 1; id <= workers; id++ {
		go func(workerID int) {
			defer func() {
				if r := recover(); r != nil {
					wp.reportError(fmt.Errorf("worker %d panic: %v", workerID, r))
				}
				wg.Done()
			}()
			wp.workerLoop(ctx, workerID, jobs)
		}(id)
	}

	// Feed tasks (producer)
	go func() {
		defer close(jobs)
		for _, t := range wp.Tasks {
			select {
			case <-ctx.Done():
				return // stop enqueuing if cancelled
			case jobs <- t:
			}
		}
	}()

	// Wait for workers or cancellation
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		// Workers also watch ctx.Done(), so just wait for them to drain.
		<-done
		return ctx.Err()
	}
}

// workerLoop consumes tasks from jobs and executes them.
func (wp *WorkerPool) workerLoop(ctx context.Context, workerID int, jobs <-chan Task) {
	for {
		select {
		case <-ctx.Done():
			return
		case task, ok := <-jobs:
			if !ok {
				return // channel closed, no more work
			}
			wp.onStart(task, workerID)

			if err := task.Process(ctx); err != nil {
				// Special-case cancellation to avoid noisy logs
				if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
					wp.reportError(fmt.Errorf("[worker %d] canceled %s: %w", workerID, task.Name(), err))
					continue
				}
				wp.reportError(fmt.Errorf("[worker %d] error in %s: %w", workerID, task.Name(), err))
				continue
			}

			wp.onDone(task, workerID)
		}
	}
}

// Helpers for defaults and hooks.

func (wp *WorkerPool) concurrency() int {
	if wp.Concurrency <= 0 {
		return 1
	}
	return wp.Concurrency
}

func (wp *WorkerPool) queueSize() int {
	if wp.QueueSize <= 0 {
		return len(wp.Tasks)
	}
	return wp.QueueSize
}

func (wp *WorkerPool) onStart(task Task, workerID int) {
	if wp.OnStart != nil {
		wp.OnStart(task, workerID)
		return
	}
	fmt.Printf("[worker %d] start %s\n", workerID, task.Name())
}

func (wp *WorkerPool) onDone(task Task, workerID int) {
	if wp.OnDone != nil {
		wp.OnDone(task)
		return
	}
	fmt.Printf("[worker %d] done  %s\n", workerID, task.Name())
}

func (wp *WorkerPool) reportError(err error) {
	if err == nil {
		return
	}
	if wp.OnError != nil {
		wp.OnError(err)
		return
	}
	fmt.Println(err)
}
