FROM golang:1.24 as builder

#Install Librdkafka
RUN apt-get update && \
    apt-get install -y librdkafka-dev 



WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o producer cmd/*.go
RUN go build -o producer ./cmd

FROM debian:bookworm-slim

WORKDIR /app
COPY --from=builder /app/producer .



CMD ["./producer"]