#!/usr/bin/env bash
set -euo pipefail

root=${1:?existing deployment directory required}
release=${2:?release directory required}
mode=${3:-archive}
sha=$(<"$release/commit")
[[ $sha =~ ^[0-9a-f]{40}$ ]] || exit 2
umask 077

compose() {
  local dir=$1 override=$2
  shift 2
  docker compose --project-name postpremium-stage0 --env-file "$root/.env" \
    -f "$dir/docker-compose.yml" -f "$dir/$override" "$@"
}

probe() {
  local dir=$1 override=$2 ca port
  ca=$(mktemp)
  port=$(compose "$dir" "$override" port caddy 8443)
  port=${port##*:}
  if compose "$dir" "$override" exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > "$ca" &&
     curl --cacert "$ca" --fail --silent --show-error --max-time 10 "https://localhost:$port/readyz"; then
    rm -f -- "$ca"
    return 0
  fi
  rm -f -- "$ca"
  return 1
}

previous=$root
previous_override=compose.prebuilt.yml
if [[ -L "$root/current" ]]; then
  previous=$(readlink -f -- "$root/current")
  previous_override=compose.release.yml
fi

mkdir -p "$root/backups"
backup=$(mktemp "$root/backups/$(date -u +%Y%m%dT%H%M%SZ)-$sha.XXXXXX")
compose "$previous" "$previous_override" exec -T postgres \
  sh -c 'exec pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$backup"

case "$mode" in
  archive) docker image load --input "$release/images.tar.gz" ;;
  registry) compose "$release" compose.release.yml pull ;;
  *) exit 2 ;;
esac
if compose "$release" compose.release.yml up --no-build --pull never -d --wait --wait-timeout 120 &&
   probe "$release" compose.release.yml; then
  ln -sfn -- "$release" "$root/current.next"
  mv -Tf -- "$root/current.next" "$root/current"
  printf '%s %s %s deployed\n' "$(date -u +%FT%TZ)" "$sha" "$(id -un)" >> "$root/deployments.log"
else
  printf '%s %s rollback\n' "$(date -u +%FT%TZ)" "$sha" >> "$root/deployments.log"
  compose "$previous" "$previous_override" up --no-build --pull never -d --wait --wait-timeout 120
  probe "$previous" "$previous_override"
  exit 1
fi
