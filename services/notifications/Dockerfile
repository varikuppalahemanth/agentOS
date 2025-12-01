# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/notifications
COPY ../.. /app
WORKDIR /app/agentOS/services/notifications
RUN go mod download
RUN go build -o /app/notifications-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/notifications-service .
CMD ["./notifications-service"]
