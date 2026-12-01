#!/usr/bin/env bash
set -euo pipefail

bundle=${1:?release archive required}
repo=${2:?local image repository required}
sha=${3:?commit SHA required}
root=$(cd -- "$(dirname -- "$0")/.." && pwd)
work=$(mktemp -d)
compose() { docker compose -f "$work/docker-compose.yml" -f "$work/compose.release.yml" "$@"; }
cleanup() {
  if [[ -f $work/compose.release.yml ]]; then
    compose --profile ai down --volumes
  fi
  rm -rf -- "$work"
}
trap cleanup EXIT

mkdir "$work/trivy"
scan_failed=0
for image in backend frontend caddy ai; do
  docker image save -o "$work/scan.tar" "$repo/$image:$sha"
  docker run --rm -v "$work/scan.tar:/scan.tar:ro" -v "$work/trivy:/root/.cache/trivy" \
    aquasec/trivy:0.76.2@sha256:8f6bb947dbc528902e11f2f5be52f7b519f6a39d5d148f41166f2040499768fb \
    image --input /scan.tar --scanners vuln --severity HIGH,CRITICAL --exit-code 1 || scan_failed=1
  rm -- "$work/scan.tar"
done
test "$scan_failed" -eq 0

tar -xf "$bundle" -C "$work"
CONSULTATION_AI_ENABLED=1 compose --profile ai up --no-build --pull never -d --wait --wait-timeout 120
compose exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > "$work/ca.crt"
for route in / /healthz /readyz /api/auth/csrf /api/v1/auth/csrf; do
  curl --cacert "$work/ca.crt" --fail --silent --show-error --max-time 10 \
    "https://localhost:${HTTPS_PORT:-8443}$route" > /dev/null
done
POSTPREMIUM_CADDY_IMAGE="$repo/caddy:$sha" docker compose -f "$root/deploy/compose.public.yml" config --quiet
docker run --rm --network none \
  -v "$root/deploy/Caddyfile.public:/etc/caddy/Caddyfile:ro" \
  "$repo/caddy:$sha" validate --config /etc/caddy/Caddyfile --adapter caddyfile
