
# Stage 1: Build the Go application
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

# Download dependencies first for better build caching
COPY go.mod go.sum ./
RUN go mod download

# Copy application source
COPY cmd/ ./cmd/
COPY internal/ ./internal/

# Build a static Linux executable
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" \
    -o /linkboard ./cmd/server

# Stage 2: Minimal production image
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

# Copy only the compiled executable
COPY --from=builder /linkboard /app/linkboard

# Run as a non-root user
USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/app/linkboard"]
