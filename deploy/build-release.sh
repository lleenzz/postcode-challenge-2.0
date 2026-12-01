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
  local -a options=(--platform linux/amd64 --tag "$(image "$name")")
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

image() {
  local name=$1
  if [[ -n ${RELEASE_IMAGE_REPOSITORY:-} ]]; then
    printf '%s/%s:%s\n' "$RELEASE_IMAGE_REPOSITORY" "$name" "$sha"
  else
    printf 'postpremium-%s:%s\n' "$name" "$sha"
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
    image: $(image backend)
  frontend:
    image: $(image frontend)
  caddy:
    image: $(image caddy)
YAML
sed -e '1d' \
  -e "/^  backend:$/a\    image: $(image backend)" \
  -e "s|^    build: ./ai-service$|    image: $(image ai)|" \
  -e 's/CONSULTATION_AI_ENABLED: "1"/CONSULTATION_AI_ENABLED: ${CONSULTATION_AI_ENABLED:-0}/' \
  "$root/docker-compose.ai.yml" >> "$stage/compose.release.yml"
files=(commit docker-compose.yml compose.release.yml deploy)
if [[ -z ${RELEASE_IMAGE_REPOSITORY:-} ]]; then
  postgres=$(docker compose -f "$stage/docker-compose.yml" -f "$stage/compose.release.yml" config --images postgres)
  [[ $postgres =~ @sha256:([0-9a-f]{64})$ ]] || {
    printf 'Release PostgreSQL image must be pinned by digest\n' >&2
    exit 2
  }
  postgres_archive="postpremium-postgres:sha256-${BASH_REMATCH[1]}"
  docker pull --platform linux/amd64 "$postgres"
  docker tag "$postgres" "$postgres_archive"
  # docker load restores tags, but may not restore the source registry digest.
  sed -i "/^services:$/a\  postgres:\\n    image: $postgres_archive" "$stage/compose.release.yml"
  docker image save --platform linux/amd64 \
    "$(image backend)" "$(image frontend)" "$(image caddy)" "$(image ai)" "$postgres_archive" |
    gzip -1 > "$stage/images.tar.gz"
  files+=(images.tar.gz)
fi
tar -C "$stage" -cf "$output" "${files[@]}"
