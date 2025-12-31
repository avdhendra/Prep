FROM golang:1.24.1 as builder

WORKDIR /app

# Install dependencies (e.g., for librdkafka)
RUN apt-get update && \
    apt-get install -y librdkafka-dev

# Copy and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the full project
COPY . .

# Build the binary
RUN go build -o consumer ./cmd

# Use a small final image
FROM debian:bookworm-slim

WORKDIR /app

# RUN apt-get update && apt-get install -y librdkafka1 && \
#     apt-get clean && rm -rf /var/lib/apt/lists/*

COPY --from=builder /app/consumer .

CMD ["./consumer"]
