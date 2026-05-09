FROM golang:1.22-alpine AS builder

WORKDIR /app

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/notification-service ./cmd/server

# Final lightweight stage
FROM alpine:latest

WORKDIR /app

# Add tzdata for timezone support
RUN apk --no-cache add tzdata

COPY --from=builder /app/notification-service .

# Create a non-root user
RUN adduser -D appuser
USER appuser

EXPOSE 50051 8080

ENTRYPOINT ["./notification-service"]
