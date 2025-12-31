package main

import (
	"consumer/internal/db"
	"consumer/internal/env"
	"consumer/internal/kafka"
	"consumer/internal/model"
	"log"
)

type config struct {
	broker  string
	groupId string
	topic   string
	db      dbConfig
}

type dbConfig struct {
	addr         string
	maxOpenConns int
	maxIdleConns int
	maxIdleTime  string
}

type application struct {
	config config
	store  model.Storage
	
}

func main() {

	cfg := config{
		broker: env.GetString("BROKER", "kafka:9092"),
		groupId: env.GetString("GROUPID","consumer-group-1"),
		topic: env.GetString("TOPIC","customers"),

		db: dbConfig{
			addr:         env.GetString("DB_ADDR", "postgres://admin:adminpassword@postgres:5432/cms?sslmode=disable"),
			maxOpenConns: env.GetInt("DB_MAX_OPEN_CONNS", 30),
			maxIdleConns: env.GetInt("DB_MAX_IDLE_CONNS", 30),
			maxIdleTime:  env.GetString("DB_MAX_IDLE_TIME", "15m"),
		},
	}

	db, err := db.InitDB(cfg.db.addr,cfg.db.maxOpenConns,cfg.db.maxIdleConns,cfg.db.maxIdleTime)

	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}


	store:=model.NewStorage(db)
	err = kafka.StartConsumer(cfg.broker,cfg.groupId , cfg.topic, store)
	if err != nil {
		log.Fatalf("Kafka consumer failed: %v", err)
	}
}
