# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/users
COPY ../.. /app
WORKDIR /app/agentOS/services/users
RUN go mod download
RUN go build -o /app/users-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/users-service .
CMD ["./users-service"]
