# Distributed Scraper System

This project is a distributed web scraper system built in Go, designed to scrape data from platforms like YouTube, Instagram, and LinkedIn. It uses Kafka for job distribution, PostgreSQL for data storage, and Prometheus/Grafana for metrics and monitoring. Each service is containerized with Docker and orchestrated using Docker Compose.

## Architecture

- **Scraper Services**: Separate Go services for YouTube, Instagram, and LinkedIn scraping.
- **Kafka**: Message broker for distributing scraping jobs and collecting results.
- **Database**: PostgreSQL for storing scraped data.
- **Metrics**: Prometheus scrapes metrics from each service; Grafana visualizes them.
- **Docker**: Each service and dependency runs in its own container.

## Project Structure

```
scrapper/
  ├── cmd/
  │    ├── youtube-scraper/
  │    ├── instagram-scraper/
  │    ├── linkedin-scraper/
  │    └── worker/
  ├── internal/
  │    ├── scraper/
  │    ├── kafka/
  │    ├── metrics/
  │    └── db/
  ├── deployments/
  │    └── docker/
  ├── configs/
  ├── go.mod
  ├── docker-compose.yml
  └── README.md
```

## Running the Project

1. **Clone the repository**
2. **Build and start all services with Docker Compose:**

```sh
docker-compose up --build
```

3. **Access Services:**
   - Prometheus: [http://localhost:9090](http://localhost:9090)
   - Grafana: [http://localhost:3000](http://localhost:3000) (default login: admin/admin)
   - PostgreSQL: [localhost:5432](localhost:5432)
   - Kafka: [localhost:9092](localhost:9092)

4. **Add your scraping logic** in the respective scraper service files under `cmd/`.

## Notes
- This is a skeleton project. You need to implement the actual scraping logic and configure credentials for each platform.
- For production, consider using Kubernetes for orchestration and secrets management. 