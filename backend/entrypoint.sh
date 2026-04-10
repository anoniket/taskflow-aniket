#!/bin/sh
# TaskFlow API entrypoint.
#
# Phase 2: minimal — just exec the API binary.
# Phase 3 will extend this to wait for Postgres, run golang-migrate,
# and apply the idempotent seed script before starting the API.
#
# `exec` is important: it replaces this shell process with the Go
# binary so that SIGTERM from Docker reaches the Go process directly
# and graceful shutdown works correctly.

set -e

exec /app/api
