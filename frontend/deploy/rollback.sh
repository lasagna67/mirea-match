#!/bin/bash
# Operator-only rollback: reuse previous images/config, NEVER run Goose down/up.
set -euo pipefail
root=${DEPLOY_ROOT:-/srv/mirea-match}
test "${ROLLBACK_SCHEMA_COMPATIBLE:-0}" = 1 || {
  echo 'Review all applied/partial migrations and set ROLLBACK_SCHEMA_COMPATIBLE=1' >&2; exit 1;
}
exec 9>"$root/.production.lock"
flock -w 900 9
if [ -n "${ROLLBACK_TARGET:-}" ]; then
  target=$ROLLBACK_TARGET
elif [ -f "$root/failed-release" ] || [ -f "$root/deploying" ]; then
  target=$(readlink "$root/current")
else
  target=$(readlink "$root/previous")
fi
[[ $target =~ ^releases/[0-9a-f]{40}$ ]]
test -f "$root/$target/frontend/deploy/.release.env"
ENV_FILE="$root/.env" PRODUCTION_LOCK_HELD=1 ROLLBACK_SCHEMA_COMPATIBLE=1 \
  bash "$root/$target/frontend/deploy/production.sh" rollback
old=$(readlink "$root/current" || true)
if [ -n "$old" ] && [ "$old" != "$target" ]; then
  ln -sfn "$old" "$root/previous.tmp"
  mv -Tf "$root/previous.tmp" "$root/previous"
fi
ln -sfn "$target" "$root/current.tmp"
mv -Tf "$root/current.tmp" "$root/current"
rm -f "$root/deploying" "$root/failed-release"
