# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/billing
COPY ../.. /app
WORKDIR /app/agentOS/services/billing
RUN go mod download
RUN go build -o /app/billing-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/billing-service .
CMD ["./billing-service"]
