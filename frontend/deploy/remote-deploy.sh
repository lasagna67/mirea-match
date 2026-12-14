#!/bin/bash
# Uploaded from the CI-tested commit. Token is read on stdin and never stored.
set -euo pipefail
umask 077
root=${DEPLOY_ROOT:-/srv/mirea-match}
sha=${1:?SHA required}
repository=${2:?repository required}
sequence=${3:?run number required}
prefix=${4:?image prefix required}
[[ $sha =~ ^[0-9a-f]{40}$ && $repository =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]]
[[ $sequence =~ ^[1-9][0-9]*$ && $prefix =~ ^ghcr.io/[a-z0-9_.-]+/[a-z0-9_.-]+$ ]]
IFS= read -r token
test -n "$token"
exec 9>"$root/.production.lock"
flock -w 900 9
# Recheck master AFTER the server lock: queued older releases cannot deploy.
head_sha=$(
  printf 'header = "Authorization: Bearer %s"\n' "$token" |
    curl --silent --show-error --fail --connect-timeout 10 --max-time 30 --config - \
      -H 'Accept: application/vnd.github+json' \
      "https://api.github.com/repos/$repository/git/ref/heads/master" |
    python3 -c 'import json,sys; print(json.load(sys.stdin)["object"]["sha"])'
)
unset token
if [ "$head_sha" != "$sha" ]; then
  echo 'Skipping stale SHA: master has advanced'
  exit 0
fi
last=0
if [ -f "$root/last-attempt" ]; then read -r last < "$root/last-attempt"; fi
[[ $last =~ ^[0-9]+$ ]]
if (( sequence < last )); then echo 'Skipping older deployment run'; exit 0; fi
# Record attempts too, so a failed newer release cannot be replaced by an old run.
printf '%s\n' "$sequence" > "$root/last-attempt"
release="$root/releases/$sha"
mkdir -p "$root/releases"
if [ -d "$release" ]; then
  echo 'Release already staged; use the existing immutable configuration'
else
  mv "$root/incoming/$sha-$sequence" "$release"
fi
config="$release/frontend/deploy"
printf 'RELEASE=%s\nIMAGE_PREFIX=%s\n' "$sha" "$prefix" > "$config/.release.env"
previous=$(readlink "$root/current" || true)
printf '%s\n' "$sha" > "$root/deploying"
# A failed or interrupted migration NEVER automatically starts the previous code.
if ! ENV_FILE="$root/.env" PRODUCTION_LOCK_HELD=1 bash "$config/production.sh"; then
  printf '%s\n' "$sha" > "$root/failed-release"
  echo 'Deployment failed. App may be stopped; review migrations before manual rollback.' >&2
  exit 1
fi
if [ -n "$previous" ] && [ "$previous" != "releases/$sha" ]; then
  ln -sfn "$previous" "$root/previous.tmp"
  mv -Tf "$root/previous.tmp" "$root/previous"
fi
ln -sfn "releases/$sha" "$root/current.tmp"
mv -Tf "$root/current.tmp" "$root/current"
rm -f "$root/deploying" "$root/failed-release"
echo "Deployed $sha"
