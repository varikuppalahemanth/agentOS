# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/auth
COPY ../.. /app
WORKDIR /app/agentOS/services/auth
RUN go mod download
RUN go build -o /app/auth-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/auth-service .
CMD ["./auth-service"]
