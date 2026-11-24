#!/usr/bin/env bash
set -euo pipefail

sha=${1:?commit SHA required}
output=${2:?archive path required}
[[ $sha =~ ^[0-9a-f]{40}$ ]] || exit 2

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
stage=$(mktemp -d)
trap 'rm -rf -- "$stage"' EXIT

docker build --platform linux/amd64 --tag "postpremium-backend:$sha" "$root/backend"
docker build --platform linux/amd64 --tag "postpremium-frontend:$sha" "$root/frontend"
docker build --platform linux/amd64 --tag "postpremium-caddy:$sha" "$root/deploy"

mkdir "$stage/deploy"
cp "$root/docker-compose.yml" "$stage/"
cp "$root/deploy/Caddyfile" "$root/deploy/deploy.sh" "$stage/deploy/"
printf '%s\n' "$sha" > "$stage/commit"
cat > "$stage/compose.release.yml" <<YAML
services:
  migrate:
    image: postpremium-backend:$sha
  backend:
    image: postpremium-backend:$sha
  frontend:
    image: postpremium-frontend:$sha
  caddy:
    image: postpremium-caddy:$sha
YAML
docker image save "postpremium-backend:$sha" "postpremium-frontend:$sha" "postpremium-caddy:$sha" |
  gzip -1 > "$stage/images.tar.gz"
tar -C "$stage" -cf "$output" commit docker-compose.yml compose.release.yml deploy images.tar.gz
