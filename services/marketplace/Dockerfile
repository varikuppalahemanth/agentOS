# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/marketplace
COPY ../.. /app
WORKDIR /app/agentOS/services/marketplace
RUN go mod download
RUN go build -o /app/marketplace-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/marketplace-service .
CMD ["./marketplace-service"]
