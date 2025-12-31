package main

import (
	"consumer/internal/consumer"
	"consumer/internal/repository"
	"consumer/internal/sentiment"
	"context"
	"os"
	"os/signal"

	"syscall"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalChan
		cancel()
	}()

	repo := repository.NewPostgresRepository()
	analyzer := sentiment.NewHTTPAnalyzer()

	svc := consumer.NewService(repo, analyzer)
	svc.Start(ctx)
}
