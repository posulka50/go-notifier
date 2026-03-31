# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY . .
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -o /bin/api    ./cmd/api    && \
    CGO_ENABLED=0 GOOS=linux go build -o /bin/worker ./cmd/worker

# API image
FROM alpine:3.19 AS api

RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /bin/api /api
ENTRYPOINT ["/api"]

# Worker image
FROM alpine:3.19 AS worker

RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /bin/worker /worker
ENTRYPOINT ["/worker"]
