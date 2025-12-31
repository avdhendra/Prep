package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// orDone merges a done channel with the input channel.
func orDone(done <-chan struct{}, input <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case v, ok := <-input:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
					return
				}
			}
		}
	}()
	return out
}

// teeDone: splits input into two outputs and stops cleanly on done.
func teeDone(done <-chan struct{}, input <-chan int) (<-chan int, <-chan int) {
	out1 := make(chan int)
	out2 := make(chan int)

	go func() {
		defer close(out1)
		defer close(out2)

		for v := range orDone(done, input) {
			o1, o2 := out1, out2
			// Deliver v to both outs exactly once (order not guaranteed).
			for i := 0; i < 2; i++ {
				select {
				case <-done:
					return
				case o1 <- v:
					o1 = nil
				case o2 <- v:
					o2 = nil
				}
			}
		}
	}()
	return out1, out2
}

// transactionGenerator simulates real-time transaction data.
func transactionGenerator(done <-chan struct{}) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 0; i < 200; i++ {
			// Send a value OR stop if canceled.
			select {
			case <-done:
				fmt.Println("Transaction Generator: Shutting down.")
				return
			case out <- rand.Intn(1000):
			}
			// Make the "delay" cancel-aware (instead of plain time.Sleep).
			select {
			case <-done:
				fmt.Println("Transaction Generator: Shutting down.")
				return
			case <-time.After(100 * time.Millisecond):
			}
		}
	}()
	return out
}

func fraudDetectionPipeline(done <-chan struct{}, input <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for transaction := range orDone(done, input) {
		if transaction > 700 {
			fmt.Println("Fraud Detection: Suspicious transaction detected:", transaction)
		} else {
			fmt.Println("Fraud Detection: Normal transaction:", transaction)
		}
	}
	fmt.Println("Fraud Detection Pipeline shut down.")
}

func analyticsPipeline(done <-chan struct{}, input <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	total := 0
	count := 0
	for transaction := range orDone(done, input) {
		fmt.Println("Analytics: Processing transaction:", transaction)
		total += transaction
		count++
	}
	if count > 0 {
		fmt.Printf("Analytics: Average transaction amount: %d\n", total/count)
	}
	fmt.Println("Analytics Pipeline shut down.")
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Cancel everything after 2s (no Sleep needed).
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := ctx.Done()

	// Source → tee → two pipelines
	source := transactionGenerator(done)
	fraudCh, analyticsCh := teeDone(done, source)

	var wg sync.WaitGroup
	wg.Add(2)
	go fraudDetectionPipeline(done, fraudCh, &wg)
	go analyticsPipeline(done, analyticsCh, &wg)

	// Wait for pipelines to finish after context cancellation closes 'done'
	wg.Wait()
	fmt.Println("Main: All pipelines stopped.")
}
