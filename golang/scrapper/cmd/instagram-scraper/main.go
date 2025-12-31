package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"scrapper/internal/db"
	"scrapper/internal/kafka"
	"scrapper/internal/metrics"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// InstagramScraper implements the Scraper interface for Instagram.
type InstagramScraper struct{}

func NewInstagramScraper() *InstagramScraper {
	return &InstagramScraper{}
}

func (s *InstagramScraper) Scrape(job interface{}) (interface{}, error) {
	// TODO: Implement Instagram scraping logic
	return nil, nil
}

func main() {
	kafkaBroker := os.Getenv("KAFKA_BROKER")
	dbConnStr := "postgres://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME") + "?sslmode=disable"

	producer, err := kafka.NewKafkaProducer(kafkaBroker)
	if err != nil {
		log.Fatalf("Failed to create Kafka producer: %v", err)
	}
	defer producer.Close()

	repo, err := db.NewPostgresRepository(dbConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer repo.Close()

	metricsCollector := metrics.NewPrometheusMetrics()
	scraperService := NewInstagramScraper()

	http.Handle("/metrics", promhttp.Handler())
	log.Println("Instagram Scraper running on :8082")

	go func() {
		job := struct{}{} // placeholder job
		result, err := scraperService.Scrape(job)
		if err == nil {
			repo.Save(context.Background(), result)
			metricsCollector.IncJobsProcessed()
		}
	}()

	log.Fatal(http.ListenAndServe(":8082", nil))
}
