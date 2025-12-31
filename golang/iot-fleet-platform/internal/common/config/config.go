package config

import (
	"os"
)

type Config struct {
	PGHost string
	PGPort string
	PGUser string
	PGPass string
	PGDB   string
	RedisAddr string
	RedisPass string
	KafkaBrokers string
	SchemaRegistry string
	JWTSecret string
	APIHTTPAddr string
	WSAddr string
}

func FromEnv() Config {
	return Config{
		PGHost: get("PGHOST","localhost"),
		PGPort: get("PGPORT","5432"),
		PGUser: get("PGUSER","postgres"),
		PGPass: get("PGPASSWORD","postgres"),
		PGDB:   get("PGDATABASE","fleet"),
		RedisAddr: get("REDIS_ADDR","localhost:6379"),
		RedisPass: get("REDIS_PASSWORD",""),
		KafkaBrokers: get("KAFKA_BROKERS","localhost:9092"),
		SchemaRegistry: get("SCHEMA_REGISTRY_URL","http://localhost:8081"),
		JWTSecret: get("JWT_SECRET","devsecret"),
		APIHTTPAddr: get("API_HTTP_ADDR",":8080"),
		WSAddr: get("WS_ADDR",":8090"),
	}
}

func get(k, def string) string { if v := os.Getenv(k); v != "" { return v }; return def }
