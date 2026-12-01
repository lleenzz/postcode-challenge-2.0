#!/usr/bin/env bash
set -euo pipefail

bundle=${1:?release archive required}
root=$(cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d)
compose() { docker compose -f "$work/docker-compose.yml" -f "$work/compose.release.yml" "$@"; }
started=0
trivy_cache=
cleanup() {
  local status=$?
  if (( started )); then
    compose --profile ai down --volumes || status=1
  fi
  if [[ -n $trivy_cache ]]; then
    docker volume rm "$trivy_cache" >/dev/null || status=1
  fi
  rm -rf -- "$work" || status=1
  exit "$status"
}
trap cleanup EXIT

tar -xf "$bundle" -C "$work"
if [[ -f $work/images.tar.gz ]]; then
  docker image load --input "$work/images.tar.gz"
fi

trivy_cache=$(docker volume create)
scan_failed=0
images=$(compose --profile ai config --images | sort -u)
while IFS= read -r image; do
  printf 'Scanning %s\n' "$image"
  # Saving by ID also supports source images referenced by registry digest.
  image_id=$(docker image inspect --format '{{.Id}}' "$image")
  docker image save --platform linux/amd64 -o "$work/scan.tar" "$image_id"
  docker run --rm -v "$work/scan.tar:/scan.tar:ro" -v "$trivy_cache:/root/.cache/trivy" \
    aquasec/trivy:0.76.2@sha256:8f6bb947dbc528902e11f2f5be52f7b519f6a39d5d148f41166f2040499768fb \
    image --input /scan.tar --scanners vuln --severity HIGH,CRITICAL --exit-code 1 --no-progress || scan_failed=1
  rm -- "$work/scan.tar"
done <<< "$images"
test "$scan_failed" -eq 0

started=1
CONSULTATION_AI_ENABLED=1 compose --profile ai up --no-build --pull never -d --wait --wait-timeout 120
compose exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > "$work/ca.crt"
for route in / /healthz /readyz /api/auth/csrf /api/v1/auth/csrf; do
  curl --cacert "$work/ca.crt" --fail --silent --show-error --max-time 10 \
    "https://localhost:${HTTPS_PORT:-8443}$route" > /dev/null
done
caddy=$(docker inspect --format '{{.Config.Image}}' "$(compose ps -q caddy)")
POSTPREMIUM_CADDY_IMAGE="$caddy" docker compose -f "$root/deploy/compose.public.yml" config --quiet
docker run --rm --network none \
  -v "$root/deploy/Caddyfile.public:/etc/caddy/Caddyfile:ro" \
  "$caddy" validate --config /etc/caddy/Caddyfile --adapter caddyfile
