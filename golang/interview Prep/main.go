package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Create new tasks
	tasks := []Task{
		&EmailTask{Email: "email1@codeheim.io", Subject: "test", MessageBody: "test"},
		&ImageProcessingTask{ImageURL: "/images/sample1.jpg"},
		&EmailTask{Email: "email2@codeheim.io", Subject: "test", MessageBody: "test"},
		&ImageProcessingTask{ImageURL: "/images/sample2.jpg"},
		&EmailTask{Email: "email3@codeheim.io", Subject: "test", MessageBody: "test"},
		&ImageProcessingTask{ImageURL: "/images/sample3.jpg"},
		&EmailTask{Email: "email4@codeheim.io", Subject: "test", MessageBody: "test"},
		&ImageProcessingTask{ImageURL: "/images/sample4.jpg"},
		&EmailTask{Email: "email5@codeheim.io", Subject: "test", MessageBody: "test"},
		&ImageProcessingTask{ImageURL: "/images/sample5.jpg"},
	}

	// Cancellation: Ctrl+C or SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Create a worker pool
	wp := &WorkerPool{
		Tasks:       tasks,
		Concurrency: 5,          // Number of workers that can run at a time
		QueueSize:   len(tasks), // optional; defaults to len(Tasks) if zero
	}

	// Run the pool (blocks until all tasks finish or context is canceled)
	start := time.Now()
	err := wp.Run(ctx)
	elapsed := time.Since(start)

	if err != nil {
		fmt.Printf("\nPool finished with error: %v (after %s)\n", err, elapsed.Truncate(time.Millisecond))
	} else {
		fmt.Printf("\nAll tasks have been processed! (in %s)\n", elapsed.Truncate(time.Millisecond))
	}
}
