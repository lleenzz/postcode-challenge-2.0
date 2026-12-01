#!/usr/bin/env bash
set -euo pipefail

root=${1:?existing deployment directory required}
release=${2:?release directory required}
mode=${3:-archive}
case "$mode" in
  archive|registry) ;;
  *) exit 2 ;;
esac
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

backup_database() (
  local backup_dir="$root/backups" dump backup expired
  local -a backups
  export LC_ALL=C
  shopt -s nullglob
  mkdir -p -- "$backup_dir"
  dump=$(mktemp "$backup_dir/.partial-$(date -u +%Y%m%dT%H%M%S.%NZ)-$sha.XXXXXXXX")
  trap 'rm -f -- "$dump"' EXIT
  trap 'exit 1' HUP INT TERM
  compose "$previous" "$previous_override" exec -T postgres \
    sh -c 'exec pg_dump -Fc -U "$POSTGRES_USER" "$POSTGRES_DB"' > "$dump"
  backup="$backup_dir/deploy-${dump##*/.partial-}.dump"
  ln -- "$dump" "$backup"

  backups=("$backup_dir"/deploy-*.dump)
  expired=$(( ${#backups[@]} - 7 ))
  if (( expired > 0 )); then
    rm -- "${backups[@]:0:expired}"
  fi
)

previous=$root
previous_override=compose.prebuilt.yml
if [[ -L "$root/current" ]]; then
  previous=$(readlink -f -- "$root/current")
  previous_override=compose.release.yml
fi

backup_database

case "$mode" in
  archive) docker image load --input "$release/images.tar.gz" ;;
  registry) compose "$release" compose.release.yml pull ;;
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
