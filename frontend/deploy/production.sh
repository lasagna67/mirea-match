#!/bin/sh
# Stop writers before schema changes; migration failure leaves the app stopped.
set -eu
cd "$(dirname "$0")"
if [ "${PRODUCTION_LOCK_HELD:-0}" != 1 ]; then
  exec 9>"${PRODUCTION_LOCK_FILE:-${DEPLOY_ROOT:-/srv/mirea-match}/.production.lock}"
  flock -n 9 || { echo 'Another production operation is running' >&2; exit 1; }
fi
mode=${1:-deploy}
case "$mode" in
  deploy) ;;
  rollback) test "${ROLLBACK_SCHEMA_COMPATIBLE:-0}" = 1 || {
    echo 'Rollback requires explicit schema compatibility review' >&2; exit 1;
  } ;;
  *) echo 'Usage: production.sh [deploy|rollback]' >&2; exit 1 ;;
esac
# Compose gives shell variables priority over env files. Enforce the staged release,
# even when an operator/login shell exported a different RELEASE or IMAGE_PREFIX.
if [ -f .release.env ]; then
  while IFS='=' read -r key value; do
    case "$key" in
      RELEASE|IMAGE_PREFIX) export "$key=$value" ;;
      *) echo 'Unexpected staged release setting' >&2; exit 1 ;;
    esac
  done < .release.env
fi
dc() {
  if [ -f .release.env ]; then
    docker compose --project-name mirea-match-production --env-file "${ENV_FILE:-.env}" --env-file .release.env -f compose.yaml "$@"
  else
    docker compose --project-name mirea-match-production --env-file "${ENV_FILE:-.env}" -f compose.yaml "$@"
  fi
}
dc config --quiet
app_domain=$(dc config --format json | python3 -c 'import json,sys; print(json.load(sys.stdin)["services"]["caddy"]["environment"]["APP_DOMAIN"])')
# Pull before stopping the working release. No build is permitted on this host.
if [ "$mode" = deploy ]; then
  dc pull --policy always
else
  dc pull --policy always frontend api-gateway auth match chat profile event notification moderation
fi
# Stop all writers, including callers using presigned upload URLs.
dc stop caddy frontend api-gateway auth match chat profile event notification moderation
# A partially started release must not continue serving after readiness fails.
failed_start() {
  status=$?
  if [ "$status" -ne 0 ]; then
    dc stop caddy frontend api-gateway auth match chat profile event notification moderation >/dev/null 2>&1 || true
  fi
  exit "$status"
}
trap failed_start EXIT
if [ "$mode" = deploy ]; then
  dc up -d --wait --wait-timeout 180 postgres auth-redis kafka minio
  for job in kafka-init minio-init; do
    dc up --no-deps --force-recreate --exit-code-from "$job" "$job"
  done
  for service in auth match chat profile event notification moderation; do
    job="migrate-$service"
    dc up --no-deps --force-recreate --exit-code-from "$job" "$job"
  done
else
  # Reuse existing storage containers; rollback must not downgrade storage images.
  dc start --wait --wait-timeout 180 postgres auth-redis kafka minio
fi
# Migration jobs were handled above. --no-deps prevents old migrations on rollback.
dc up -d --no-deps --no-build --wait --wait-timeout 300 \
  caddy frontend auth match chat profile event notification moderation api-gateway
dc exec -T api-gateway wget -q -O /dev/null http://127.0.0.1:8080/ready
dc exec -T frontend wget -q -O /dev/null http://127.0.0.1:8080/health
# Verify HTTPS, certificate trust and the SPA route through the public proxy.
curl --fail --silent --show-error --retry 5 --retry-delay 3 --retry-all-errors \
  --connect-timeout 10 --max-time 20 "https://$app_domain/login" >/dev/null
