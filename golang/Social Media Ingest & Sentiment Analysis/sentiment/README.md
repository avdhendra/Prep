# Sentiment API Service

FastAPI service for sentiment analysis using TextBlob.

## Build
```
docker build -t sentiment-api .
```

## Run (standalone)
```
uvicorn main:app --host 0.0.0.0 --port 8000
```

## Endpoints
- `POST /analyze` with `{ "text": "..." }` returns `{ "sentiment": "positive|negative|neutral" }` 