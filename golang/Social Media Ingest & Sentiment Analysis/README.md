# Social Media Ingest & Sentiment Analysis

## Overview
This project is a full-stack, concurrent Go application that simulates fetching social media posts, processes them through Kafka, analyzes sentiment using a Python FastAPI service, and stores results in PostgreSQL. Alerts are logged if more than 10 negative posts appear in the last 5 minutes.

## Architecture
- **Go Producer**: Simulates fetching tweets/Reddit posts every second, sends to Kafka (`raw-posts` topic).
- **Kafka**: Message queue for raw posts.
- **Go Consumer**: Worker pool consumes, cleans, calls sentiment API, inserts into Postgres, and logs alerts.
- **Python FastAPI**: Sentiment analysis using TextBlob.
- **PostgreSQL**: Stores posts and sentiment results.
- **Docker Compose**: Orchestrates all services.

## Setup
1. **Clone the repo**
2. **Configure environment**: Edit `.env` as needed (default values provided).
3. **Build and run**:
   ```sh
   docker-compose up --build
   ```
4. **Initialize DB**:
   After Postgres is up, run:
   ```sh
   docker-compose exec postgres psql -U $POSTGRES_USER -d $POSTGRES_DB -f /app/consumer/schema.sql
   ```
   (Or use a migration tool.)

## Endpoints
- **Sentiment API**: `POST /analyze` with `{ "text": "..." }` returns `{ "sentiment": "positive|negative|neutral" }`

## Tech Stack
- Go, Python (FastAPI), Kafka, PostgreSQL, Docker Compose
- Libraries: `confluent-kafka-go`, `pgx`, `textblob`, `fastapi`, `uvicorn`

## Notes
- All services are networked via Docker Compose.
- Producer and consumer are built as separate Go services.
- Sentiment API is stateless and can be scaled.
- Alerts are logged to stdout by the consumer.

## Development
- To add more platforms or change fetch frequency, edit `producer/main.go`.
- To improve sentiment logic, edit `sentiment/main.py`.

## License
MIT 