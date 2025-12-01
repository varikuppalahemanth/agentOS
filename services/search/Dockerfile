# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/search
COPY ../.. /app
WORKDIR /app/agentOS/services/search
RUN go mod download
RUN go build -o /app/search-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/search-service .
CMD ["./search-service"]
