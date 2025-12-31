package main

import (
	"context"
	"log"
	"time"
	ck "github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/example/iot-fleet-platform/internal/common/config"
	"github.com/example/iot-fleet-platform/internal/common/db"
)

func main() {
	cfg := config.FromEnv()
	_ = db.MustPool(context.Background(), cfg.PGHost, cfg.PGPort, cfg.PGUser, cfg.PGPass, cfg.PGDB)
	c, err := ck.NewConsumer(&ck.ConfigMap{"bootstrap.servers": cfg.KafkaBrokers, "group.id": "telemetry-ingest", "auto.offset.reset":"earliest"})
	if err != nil { log.Fatal(err) }
	defer c.Close()
	if err := c.SubscribeTopics([]string{"telemetry.raw"}, nil); err != nil { log.Fatal(err) }
	log.Println("telemetry-ingest consuming telemetry.raw")
	for {
		ev := c.Poll(100)
		switch e := ev.(type) {
		case *ck.Message:
			// TODO: parse payload, write to DB, publish to telemetry.enriched
			log.Printf("ingested %s", string(e.Value))
		case ck.Error:
			log.Println("kafka error:", e)
		default:
			time.Sleep(10*time.Millisecond)
		}
	}
}
