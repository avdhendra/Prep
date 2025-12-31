package fetcher

import (
	"context"
	"fmt"
	"time"
)

type Post struct {
	Platform string
	Content  string
}

type PostFetcher interface {
	Fetch(ctx context.Context) (Post, error)
}

func FetchPosts(ctx context.Context, out chan<- Post, f PostFetcher, errChan chan<- error) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			post, err := f.Fetch(ctx)
			if err != nil {
				errChan <- fmt.Errorf("[%s] fetch error: %w", post.Platform, err)
				time.Sleep(2 * time.Second)
				continue
			}
			if post.Content != "" {
				out <- post
			}
			time.Sleep(1 * time.Second)
		}
	}
}
