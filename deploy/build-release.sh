#!/usr/bin/env bash
set -euo pipefail

sha=${1:?commit SHA required}
output=${2:?archive path required}
[[ $sha =~ ^[0-9a-f]{40}$ ]] || exit 2

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT

build_image() {
  local name=$1 context=$2
  local -a options=(--platform linux/amd64 --tag "postpremium-$name:$sha")
  if [[ -n ${BUILDX_CACHE_FROM:-}${BUILDX_CACHE_TO:-} ]]; then
    if [[ -n ${BUILDX_CACHE_FROM:-} && -f "$BUILDX_CACHE_FROM/$name/index.json" ]]; then
      options+=(--cache-from "type=local,src=$BUILDX_CACHE_FROM/$name")
    fi
    if [[ -n ${BUILDX_CACHE_TO:-} ]]; then
      mkdir -p -- "$BUILDX_CACHE_TO"
      options+=(--cache-to "type=local,dest=$BUILDX_CACHE_TO/$name,mode=max")
    fi
    docker buildx build --load "${options[@]}" "$root/$context"
  else
    docker build "${options[@]}" "$root/$context"
  fi
}

build_image backend backend
build_image frontend frontend
build_image caddy deploy
build_image ai ai-service

mkdir "$stage/deploy"
cp "$root/docker-compose.yml" "$stage/"
cp "$root/deploy/Caddyfile" "$root/deploy/deploy.sh" "$stage/deploy/"
printf '%s\n' "$sha" > "$stage/commit"
cat > "$stage/compose.release.yml" <<YAML
services:
  migrate:
    image: postpremium-backend:$sha
  frontend:
    image: postpremium-frontend:$sha
  caddy:
    image: postpremium-caddy:$sha
YAML
sed -e '1d' \
  -e "/^  backend:$/a\    image: postpremium-backend:$sha" \
  -e "s|^    build: ./ai-service$|    image: postpremium-ai:$sha|" \
  -e 's/CONSULTATION_AI_ENABLED: "1"/CONSULTATION_AI_ENABLED: ${CONSULTATION_AI_ENABLED:-0}/' \
  "$root/docker-compose.ai.yml" >> "$stage/compose.release.yml"
docker image save "postpremium-backend:$sha" "postpremium-frontend:$sha" "postpremium-caddy:$sha" "postpremium-ai:$sha" |
  gzip -1 > "$stage/images.tar.gz"
tar -C "$stage" -cf "$output" commit docker-compose.yml compose.release.yml deploy images.tar.gz
