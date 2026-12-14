#!/bin/sh
# Serialize production operations on this VPS and fail before starting app on migration errors.
set -eu
cd "$(dirname "$0")"
exec 9>.production.lock
flock -n 9 || { echo 'Another production operation is running' >&2; exit 1; }
dc() { docker compose --env-file .env -f compose.yaml "$@"; }
dc config --quiet
# Stop writers before schema changes, including callers using presigned upload URLs.
dc stop caddy frontend api-gateway auth match chat profile event notification moderation
dc up -d --wait postgres auth-redis kafka minio
for job in kafka-init minio-init; do
  dc up --no-deps --force-recreate --exit-code-from "$job" "$job"
done
for service in auth match chat profile event notification moderation; do
  job="migrate-$service"
  dc up --no-deps --force-recreate --exit-code-from "$job" "$job"
done
dc up -d --no-build --wait --wait-timeout 300
