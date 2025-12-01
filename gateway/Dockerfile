# Build stage
FROM golang:1.21-alpine AS builder

# Set working directory for entire monorepo
WORKDIR /app

# Copy full monorepo into container
COPY . .

# Move to service directory
WORKDIR /app/agentOS/gateway

# Force direct module download to avoid proxy issues
ENV GOPROXY=direct
ENV GOPRIVATE=github.com/agentOS/*
ENV GONOSUMDB=github.com/agentOS/*

# Download dependencies
RUN go mod download

# Build the service
RUN go build -o /app/gateway .

# Runtime stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/gateway .

EXPOSE 8080
CMD ["./gateway"]

