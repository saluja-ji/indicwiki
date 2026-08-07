# Build Stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy dependency manifests
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server ./cmd/server

# Production Runtime Stage
FROM alpine:3.19

WORKDIR /app

# Install CA certificates for HTTPS requests (Gemini API & Wikimedia APIs)
RUN apk add --no-cache ca-certificates tzdata

# Copy binary and required static / config assets
COPY --from=builder /app/server /app/server
COPY --from=builder /app/web /app/web
COPY --from=builder /app/authors.json /app/authors.json

# Default port
ENV PORT=8080
EXPOSE 8080

CMD ["/app/server"]
