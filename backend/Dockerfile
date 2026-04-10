# syntax=docker/dockerfile:1.7

# ============================================================================
# Stage 1: Builder — compile Go API binary AND golang-migrate CLI
# ============================================================================
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build

# Cache dependencies in a separate layer so code changes don't invalidate them
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build the static API binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -ldflags="-s -w" -trimpath -o /app/api ./cmd/api

# Build golang-migrate CLI from source with the postgres driver tag.
# Builds in-tree (any arch) and produces a static binary at /go/bin/migrate.
RUN CGO_ENABLED=0 go install -tags postgres \
    github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.1

# ============================================================================
# Stage 2: Runtime — minimal Alpine with both binaries, migrations, seed, psql
# ============================================================================
FROM alpine:3.20

# ca-certificates       — for HTTPS calls
# wget                  — docker-compose healthcheck hits /health via wget
# postgresql-client     — for psql, needed by entrypoint.sh to run the seed
RUN apk add --no-cache ca-certificates wget postgresql-client

COPY --from=builder /app/api           /app/api
COPY --from=builder /go/bin/migrate    /usr/local/bin/migrate

# Migrations and seed scripts are copied into the image so the entrypoint
# can apply them on startup without any host-side setup.
COPY migrations /migrations
COPY seed       /seed

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

EXPOSE 8080

ENTRYPOINT ["/entrypoint.sh"]
