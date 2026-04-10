#!/bin/sh
# TaskFlow API entrypoint.
#
# Runs on every container start in this exact order:
#
#   1. Wait for Postgres to accept connections
#   2. Apply all pending golang-migrate migrations (idempotent)
#   3. Run the idempotent seed script (safe via ON CONFLICT DO NOTHING)
#   4. exec the Go API binary so SIGTERM from Docker reaches it directly
#
# This satisfies the assignment's "docker compose up with zero manual steps"
# requirement: one command, fully seeded database, live API.

set -e

echo "[entrypoint] waiting for database..."
until pg_isready -d "$DATABASE_URL" > /dev/null 2>&1; do
  sleep 1
done
echo "[entrypoint] database is ready"

echo "[entrypoint] applying migrations..."
/usr/local/bin/migrate -path /migrations -database "$DATABASE_URL" up

echo "[entrypoint] running idempotent seed..."
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f /seed/seed.sql

echo "[entrypoint] starting API..."
exec /app/api
