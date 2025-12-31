package circuit

import (
	"context"
	"time"
	"github.com/sony/gobreaker"
)

func New(name string) *gobreaker.CircuitBreaker {
	st := gobreaker.Settings{
		Name: name,
		Interval: 60 * time.Second,
		Timeout: 10 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool { return counts.ConsecutiveFailures >= 5 },
	}
	return gobreaker.NewCircuitBreaker(st)
}

func Exec[T any](ctx context.Context, cb *gobreaker.CircuitBreaker, fn func(context.Context) (T, error)) (T, error) {
	res, err := cb.Execute(func() (any, error) { return fn(ctx) })
	if err != nil { var zero T; return zero, err }
	return res.(T), nil
}
