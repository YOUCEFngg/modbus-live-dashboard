# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install git (needed for go modules)
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the dashboard binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o dashboard cmd/dashboard/main.go

# Runtime stage - minimal image
FROM alpine:latest

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/dashboard .

# Copy web assets (if not embedded, for now we embed)
# COPY --from=builder /app/cmd/dashboard/web ./web

# Copy config (mount at runtime instead)
# COPY config.yaml .

# Expose port
EXPOSE 8080

# Run
ENTRYPOINT ["./dashboard"]