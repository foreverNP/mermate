FROM golang:1.24-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -trimpath -o /app/mermate ./cmd/main.go

FROM alpine:3.17

RUN apk add --no-cache ca-certificates tzdata

RUN mkdir -p /var/log/mermate

WORKDIR /app

COPY --from=builder /app/mermate .

ENV APP_NAME=mermate \
    APP_PORT=8080 \
    MONGO_HOST=mongo \
    MONGO_PORT=27017 \
    MONGO_USERNAME=admin \
    MONGO_PASSWORD=password123 \
    MONGO_DATABASE=mermate \
    MONGO_CONNECT_TIMEOUT=10s \
    REDIS_ADDR=redis:6379 \
    REDIS_PASSWORD=redispass \
    AUTH_SECRET=your_secret \
    AUTH_ACCESS_TOKEN_TTL=15m \
    AUTH_REFRESH_TOKEN_TTL=25m \
    USER_BCRYPT_COST=12 \
    AI_SERVICE_ADDRESS=ai_service:50051 

CMD ["./mermate"]
