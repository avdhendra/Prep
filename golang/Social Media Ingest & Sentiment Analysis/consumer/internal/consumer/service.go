package consumer

import (
	"consumer/internal/repository"
	"consumer/internal/sentiment"
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	ckafka "github.com/confluentinc/confluent-kafka-go/kafka"
)

type Service struct {
	repo     repository.PostRepository
	analyzer *sentiment.HTTPAnalyzer
}

func NewService(repo repository.PostRepository, analyzer *sentiment.HTTPAnalyzer) *Service {
	return &Service{repo: repo, analyzer: analyzer}
}

func (s *Service) Start(ctx context.Context) {
	broker := os.Getenv("KAFKA_BROKER")
	if broker == "" {
		broker = "localhost:9092"
	}

	consumer, err := ckafka.NewConsumer(&ckafka.ConfigMap{
		"bootstrap.servers": broker,
		"group.id":          "sm-consumer-group",
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		panic(err)
	}
	defer consumer.Close()
	consumer.Subscribe("raw-posts", nil)

	jobs := make(chan *ckafka.Message, 100)
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go s.worker(jobs, &wg)
	}
	go s.alertIfNegative()
	go s.consumeLoop(ctx, consumer, jobs)

	<-ctx.Done()
	close(jobs)
	wg.Wait()
}

func (s *Service) consumeLoop(ctx context.Context, consumer *ckafka.Consumer, jobs chan<- *ckafka.Message) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			event := consumer.Poll(100)
			if event == nil {
				continue
			}
			switch e := event.(type) {
			case *ckafka.Message:
				jobs <- e
			}
		}
	}
}

func (s *Service) alertIfNegative() {
	for {
		time.Sleep(30 * time.Second)
		since := time.Now().Add(-5 * time.Minute)
		posts, err := s.repo.Query("", "negative", since)
		if err == nil && len(posts) > 10 {
			fmt.Println("ALERT: More than 10 negative posts in the last 5 minutes!")
		}
	}
}

func (s *Service) worker(jobs <-chan *ckafka.Message, wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range jobs {
		parts := strings.SplitN(string(msg.Value), "|", 3)
		if len(parts) != 3 {
			continue
		}
		platform, content, tsStr := parts[0], parts[1], parts[2]
		ts, err := strconv.ParseInt(tsStr, 10, 64)
		if err != nil {
			fmt.Println("Invalid timestamp:", err)
			continue
		}
		sentiment, err := s.analyzer.Analyze(cleanText(content))
		if err != nil {
			fmt.Println("Sentiment analysis error:", err)
			continue
		}
		post := repository.Post{
			Platform:  platform,
			Content:   content,
			Sentiment: sentiment,
			Timestamp: time.Unix(ts, 0),
		}
		if err := s.repo.Insert(post); err != nil {
			fmt.Println("Database insert error:", err)
		}
	}
}

func cleanText(text string) string {
	re := regexp.MustCompile(`[^a-zA-Z0-9\s]`)
	return strings.TrimSpace(re.ReplaceAllString(text, ""))
}