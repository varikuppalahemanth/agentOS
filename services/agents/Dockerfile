# Build stage
FROM golang:1.21-alpine AS builder
WORKDIR /app/agentOS/services/agents
COPY ../.. /app
WORKDIR /app/agentOS/services/agents
RUN go mod download
RUN go build -o /app/agents-service ./main.go

# Run stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/agents-service .
CMD ["./agents-service"]
