package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"producer/fetcher"
	"producer/kafka"

	"syscall"
	"time"
)

func main() {
broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}
	producer := kafka.NewProducer(broker)
	defer producer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		<-c
		cancel()
	}()

	twitterFetcher := &fetcher.TwitterFetcher{
		BearerToken: os.Getenv("TWITTER_BEARER_TOKEN"),
		Query:       "golang OR tech",
	}
	redditFetcher := &fetcher.RedditFetcher{
		Subreddit: "technology",
	}

	postChan := make(chan fetcher.Post)
	errChan := make(chan error)

	go fetcher.FetchPosts(ctx, postChan, twitterFetcher, errChan)
	go fetcher.FetchPosts(ctx, postChan, redditFetcher, errChan)

	for {
		select {
		case <-ctx.Done():
			return
		case post := <-postChan:
			value := fmt.Sprintf("%s|%s|%d", post.Platform, post.Content, time.Now().Unix())
			producer.Send("raw-posts", value)
		case err := <-errChan:
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
	}
}