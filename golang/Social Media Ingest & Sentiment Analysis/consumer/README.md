# Consumer Service

Consumes posts from Kafka, cleans text, calls sentiment API, inserts into Postgres, and logs alerts.

## Build
```
docker build -t consumer .
```

## Run (standalone)
```
KAFKA_BROKER=localhost:9092 SENTIMENT_API_URL=http://localhost:8000 POSTGRES_DSN=postgres://smuser:smpassword@localhost:5432/socialmedia?sslmode=disable go run main.go
```

## Environment Variables
- `KAFKA_BROKER` (default: localhost:9092)
- `SENTIMENT_API_URL` (default: http://localhost:8000)
- `POSTGRES_DSN` (default: postgres://smuser:smpassword@localhost:5432/socialmedia?sslmode=disable) 