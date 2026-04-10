# syntax=docker/dockerfile:1.7

# ============================================================================
# Stage 1: Builder — compile the Go binary with full toolchain
# ============================================================================
FROM golang:1.26-alpine AS builder

WORKDIR /build

# Cache dependencies in a separate layer so code changes don't invalidate them
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build a static binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -ldflags="-s -w" -trimpath -o /app/api ./cmd/api

# ============================================================================
# Stage 2: Runtime — minimal Alpine image with just the binary
# ============================================================================
FROM alpine:3.20

# ca-certificates: required for any HTTPS calls the binary makes
# wget: used by the docker-compose healthcheck to hit /health
RUN apk add --no-cache ca-certificates wget

COPY --from=builder /app/api /app/api
COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/entrypoint.sh"]
