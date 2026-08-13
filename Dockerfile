# Multi-stage build
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Build the application
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o sonar-reporter ./cmd/sonar-reporter/main.go

# Final stage - minimal runtime image
FROM alpine:3.18

# Install ca-certificates for HTTPS
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/sonar-reporter .

# Set default environment
ENV SONAR_URL=http://localhost:9000

# Run the application
ENTRYPOINT ["/app/sonar-reporter"]
