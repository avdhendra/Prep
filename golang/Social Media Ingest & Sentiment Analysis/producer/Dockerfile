FROM golang:1.21-alpine as builder
WORKDIR /app
COPY go.mod .
RUN go mod download
COPY . .
RUN go build -o producer main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/producer .
CMD ["./producer"] 