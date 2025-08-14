# syntax=docker/dockerfile:1
FROM golang:1.23 AS builder

WORKDIR /app

# Install swag for swagger docs (optional, skip if pre-generated)
RUN go install github.com/swaggo/swag/cmd/swag@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Generate Swagger docs (if you have annotations in controllers)
RUN swag init -g controllers/tenant_controller.go -o docs || echo "Swagger skipped"

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Final minimal image
FROM alpine:3.19

WORKDIR /app
COPY --from=builder /app/main .
COPY public ./public

# Environment variables (override in docker-compose)
ENV HTTP_PORT=8000 \
    DB_URL=postgres://postgres:postgres@db:5432/app?sslmode=disable \
    RABBIT_URL=amqp://guest:guest@rabbitmq:5672/ \
    JWT_PUBLIC="" \
    JWT_ISSUER=example \
    JWT_AUD=example \
    WORKERS=2

EXPOSE 8000
CMD ["./main"]
