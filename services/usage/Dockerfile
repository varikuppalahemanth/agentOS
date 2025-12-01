# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/usage
COPY ../.. /app
WORKDIR /app/agentOS/services/usage
RUN go mod download
RUN go build -o /app/usage-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/usage-service .
CMD ["./usage-service"]
