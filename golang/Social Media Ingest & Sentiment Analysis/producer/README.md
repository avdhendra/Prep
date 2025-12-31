# Producer Service

Simulates fetching tweets/Reddit posts and sends them to Kafka every second.

## Build
```
docker build -t producer .
```

## Run (standalone)
```
KAFKA_BROKER=localhost:9092 go run main.go
```

## Environment Variables
- `KAFKA_BROKER` (default: localhost:9092) 