package main

import (
	"context"
	"fmt"
	"time"
)

type RateLimiter struct {
	token    chan struct{}
	interval time.Duration
}

func NewRateLimiter(rate int, capacity int) *RateLimiter {
	r1 := &RateLimiter{
		token:    make(chan struct{}, capacity),
		interval: time.Second / time.Duration(rate),
	}

	for i := 0; i < capacity; i++ {
		r1.token <- struct{}{}
	}

	go func() {
		ticker := time.NewTicker(r1.interval)
		defer ticker.Stop()
		for range ticker.C {
			select {
			case r1.token <- struct{}{}:
			default:
			}
		}
	}()
	return r1

}

func (r1 *RateLimiter) Allow(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		fmt.Println("Request Timeout !")
		return false
	case <-r1.token:
		return true
	}
}

func rateLimiter_context() {
	limiter := NewRateLimiter(2, 5) // 2 request/sec max 5 burst

	for i := 1; i <= 10; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond) // 500ms timeout
		defer cancel()
		if limiter.Allow(ctx) {
			fmt.Println("Request", i, "Processed at", time.Now())
		} else {
			fmt.Println("Request", i, "Rate limited!")
		}
		time.Sleep(300 * time.Millisecond)
	}
}
