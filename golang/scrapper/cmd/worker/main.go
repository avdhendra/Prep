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

func main() {
	kafkaBroker := os.Getenv("KAFKA_BROKER")
	dbConnStr := "postgres://" + os.Getenv("DB_USER") + ":" + os.Getenv("DB_PASSWORD") + "@" + os.Getenv("DB_HOST") + ":" + os.Getenv("DB_PORT") + "/" + os.Getenv("DB_NAME") + "?sslmode=disable"

	consumer, err := kafka.NewKafkaConsumer(kafkaBroker, "worker-group")
	if err != nil {
		log.Fatalf("Failed to create Kafka consumer: %v", err)
	}
	defer consumer.Close()

	repo, err := db.NewPostgresRepository(dbConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer repo.Close()

	metricsCollector := metrics.NewPrometheusMetrics()

	http.Handle("/metrics", promhttp.Handler())
	log.Println("Worker running on :8084")

	go func() {
		topics := []string{"scrape-results"}
		err := consumer.Consume(topics, func(key, value []byte) error {
			// TODO: Unmarshal value and save to DB
			repo.Save(context.Background(), value)
			metricsCollector.IncJobsProcessed()
			return nil
		})
		if err != nil {
			log.Printf("Error consuming messages: %v", err)
		}
	}()

	log.Fatal(http.ListenAndServe(":8084", nil))
}
