package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

/***************
 * Task types  *
 ***************/

// Task is the unit of work. It should be fast to allocate and safe to share.
type Task interface {
	// Process executes the task. Respect ctx for cancellation.
	// Return an error to signal failure; the pool will log it.
	Process(ctx context.Context) error
	// Name returns a short identifier for logs/metrics.
	Name() string
}

// EmailTask is a fake email sender.
type EmailTask struct {
	Email       string
	Subject     string
	MessageBody string
}

func (t *EmailTask) Name() string { return "EmailTask(" + t.Email + ")" }

func (t *EmailTask) Process(ctx context.Context) error {
	fmt.Printf("→ sending email to %s (sub: %q)\n", t.Email, t.Subject)
	// Simulate a time-consuming process (respect ctx)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(2 * time.Second):
	}
	// In real life: use SMTP/API here; return any error from the call.
	return nil
}

// ImageProcessingTask simulates some CPU/IO work.
type ImageProcessingTask struct {
	ImageURL string
}

func (t *ImageProcessingTask) Name() string { return "ImageTask(" + t.ImageURL + ")" }

func (t *ImageProcessingTask) Process(ctx context.Context) error {
	fmt.Printf("→ processing image %s\n", t.ImageURL)
	// Simulate a time-consuming process (respect ctx)
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(5 * time.Second):
	}
	// In real life: decode/resize/write; return any error found.
	return nil
}

/*****************
 * Worker  Pool  *
 *****************/

type WorkerPool struct {
	Tasks       []Task
	Concurrency int           // workers count; if <=0, defaults to 1
	QueueSize   int           // buffer size for jobs channel; if 0, defaults to len(Tasks)
	OnError     func(error)   // optional hook for errors
	OnDone      func(Task)    // optional hook after success
	OnStart     func(Task, int) // optional hook before a worker starts a task
}

// Run executes all tasks with bounded concurrency. Blocks until complete or ctx canceled.
// Returns the first error encountered from cancellation; individual task errors are logged via OnError.
func (wp *WorkerPool) Run(ctx context.Context) error {
	if len(wp.Tasks) == 0 {
		return nil
	}
	workers := wp.Concurrency
	if workers <= 0 {
		workers = 1
	}
	qsize := wp.QueueSize
	if qsize <= 0 {
		qsize = len(wp.Tasks)
	}

	jobs := make(chan Task, qsize)
	var wg sync.WaitGroup

	// Start workers
	wg.Add(workers)
	for i := 1; i <= workers; i++ {
		go func(id int) {
			defer func() {
				// Ensure a panic in a task doesn't kill the whole program silently.
				if r := recover(); r != nil {
					err := fmt.Errorf("worker %d panic: %v", id, r)
					if wp.OnError != nil {
						wp.OnError(err)
					} else {
						fmt.Println(err)
					}
				}
				wg.Done()
			}()

			for {
				select {
				case <-ctx.Done():
					return
				case task, ok := <-jobs:
					if !ok {
						return
					}
					if wp.OnStart != nil {
						wp.OnStart(task, id)
					} else {
						fmt.Printf("[worker %d] start %s\n", id, task.Name())
					}

					if err := task.Process(ctx); err != nil {
						if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
							// Silent-ish on global cancellation
							if wp.OnError != nil {
								wp.OnError(fmt.Errorf("[worker %d] canceled %s: %w", id, task.Name(), err))
							} else {
								fmt.Printf("[worker %d] canceled %s: %v\n", id, task.Name(), err)
							}
							continue
						}
						if wp.OnError != nil {
							wp.OnError(fmt.Errorf("[worker %d] error in %s: %w", id, task.Name(), err))
						} else {
							fmt.Printf("[worker %d] error in %s: %v\n", id, task.Name(), err)
						}
					} else {
						if wp.OnDone != nil {
							wp.OnDone(task)
						} else {
							fmt.Printf("[worker %d] done  %s\n", id, task.Name())
						}
					}
				}
			}
		}(i)
	}

	// Producer: feed tasks
	go func() {
		defer close(jobs)
		for _, t := range wp.Tasks {
			select {
			case <-ctx.Done():
				return
			case jobs <- t:
			}
		}
	}()

	// Wait for workers to drain or for cancellation
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		// Workers will exit because they also select on ctx.Done
		<-done
		return ctx.Err()
	}
}
