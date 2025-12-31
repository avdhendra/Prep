package redisx

import (
	"context"
	"github.com/redis/go-redis/v9"
)

func Client(addr, pass string) *redis.Client {
	return redis.NewClient(&redis.Options{Addr: addr, Password: pass})
}

func Ping(ctx context.Context, c *redis.Client) error { return c.Ping(ctx).Err() }
