// go run main.go
package main

import (
	"context"
	"fmt"
	"time"
)

type Limiter struct {
	rate   int              // tokens per second
	burst  int              // max bucket size
	token  chan struct{}    // the bucket (buffered channel)
	cancel context.CancelFunc
}

func NewLimiter(rate, burst int) *Limiter {
	// Fix 1: guard should be <= 0 and message says "must be > 0"
	if rate <= 0 || burst <= 0 {
		panic("rate and burst must be > 0")
	}

	ctx, cancel := context.WithCancel(context.Background())
	l := &Limiter{
		rate:   rate,
		burst:  burst,
		token:  make(chan struct{}, burst),
		cancel: cancel,
	}

	// Fix 2: prefill the bucket with 'burst' tokens (not a hardcoded 10)
	for i := 0; i < burst; i++ {
		l.token <- struct{}{}
	}

	// Refill goroutine: add 1 token every (1/rate) seconds, but never overfill.
	go func() {
		t := time.NewTicker(time.Second / time.Duration(rate))
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				select {
				case l.token <- struct{}{}:
					// added one token
				default:
					// bucket already full; skip (non-blocking)
				}
			}
		}
	}()

	return l
}



// Non-blocking acquire: return false immediately if no token available.
func (l *Limiter) TryTake() bool {
	select {
	case <-l.token:
		return true
	default:
		return false
	}
}



func (l *Limiter) Stop() {
	l.cancel()
}

// For demo/printing
func stamp() string { return time.Now().Format("15:04:05.000") }

func main_92() {
	rate, burst := 5, 1
	lim := NewLimiter(rate, burst)
	defer lim.Stop()

	fmt.Printf("Limiter started at %s (rate=%d/sec, burst=%d)\n\n", stamp(), rate, burst)

	// ---------------------------
	// Phase 1: Exceed the burst
	// ---------------------------
	fmt.Println("Phase 1: Firing 30 immediate requests with TryTake()...")
	allowed1, denied1 := 0, 0
	for i := 1; i <= 9; i++ {
		if lim.TryTake() {
			allowed1++
			fmt.Printf("%s  ALLOWED  req#%02d\n", stamp(), i)
		} else {
			denied1++
			fmt.Printf("%s  DENIED   req#%02d  (no tokens available)\n", stamp(), i)
		}
	}
	fmt.Printf("Phase 1 summary: allowed=%d, denied=%d\n\n", allowed1, denied1)



	fmt.Println("\nDone.")
	// main_5()
}
