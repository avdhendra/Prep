package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"scrapper/internal/db"
	"scrapper/internal/kafka"
	"scrapper/internal/metrics"
	"scrapper/internal/scraper"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	// Load config from environment
	kafkaBroker := os.Getenv("KAFKA_BROKER")
	dbConnStr := "postgres://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME") + "?sslmode=disable"

	// Dependency injection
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
	scraperService := scraper.NewYouTubeScraper()

	http.Handle("/metrics", promhttp.Handler())
	log.Println("YouTube Scraper running on :8081")

	// Example: receive a job (in real use, this would come from Kafka)
	go func() {
		job := struct{}{} // placeholder job
		result, err := scraperService.Scrape(job)
		if err == nil {
			repo.Save(context.Background(), result)
			metricsCollector.IncJobsProcessed()
		}
	}()

	log.Fatal(http.ListenAndServe(":8081", nil))
}
