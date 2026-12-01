#!/usr/bin/env bash
set -euo pipefail

receiver=$(dirname -- "$0")/receive-release.sh
workdir=$(mktemp -d)
trap 'rm -rf -- "$workdir"' EXIT

mkdir -p "$workdir/bundle/deploy"
touch "$workdir/bundle/commit" "$workdir/bundle/docker-compose.yml" \
  "$workdir/bundle/compose.release.yml" "$workdir/bundle/deploy/Caddyfile"
cat > "$workdir/bundle/deploy/deploy.sh" <<'DEPLOY'
set -eu
case "$3" in
  archive) test -s "$2/images.tar.gz" ;;
  registry) test ! -e "$2/images.tar.gz" ;;
  *) exit 2 ;;
esac
touch "$1/deploy-called"
test ! -e "$1/fail-deploy"
DEPLOY
head -c 16384 /dev/zero > "$workdir/bundle/images.tar.gz"
tar --blocking-factor=1 -cf "$workdir/release.tar" -C "$workdir/bundle" \
  commit docker-compose.yml compose.release.yml deploy/Caddyfile deploy/deploy.sh images.tar.gz

bash "$receiver" "$workdir/success" < "$workdir/release.tar"
test -f "$workdir/success/deploy-called"

tar -cf "$workdir/registry.tar" -C "$workdir/bundle" \
  commit docker-compose.yml compose.release.yml deploy/Caddyfile deploy/deploy.sh
bash "$receiver" "$workdir/registry" registry < "$workdir/registry.tar"
test -f "$workdir/registry/deploy-called"

mkdir "$workdir/failed-deploy"
touch "$workdir/failed-deploy/fail-deploy"
if bash "$receiver" "$workdir/failed-deploy" < "$workdir/release.tar"; then
  echo 'Receiver should return a nonzero exit status when deploy fails' >&2
  exit 1
fi
test -f "$workdir/failed-deploy/deploy-called"

truncate -s -8192 "$workdir/release.tar"
if bash "$receiver" "$workdir/truncated" < "$workdir/release.tar" 2> "$workdir/truncated.log"; then
  echo 'Receiver should return a nonzero exit status for a truncated archive' >&2
  exit 1
fi
test ! -e "$workdir/truncated/deploy-called"

for root in "$workdir/success" "$workdir/failed-deploy" "$workdir/truncated"; do
  releases=("$root"/releases/release.*)
  test -f "${releases[0]}/commit"
  if [[ -e "${releases[0]}/images.tar.gz" ]]; then
    printf 'Image archive remains in %s\n' "${releases[0]}" >&2
    exit 1
  fi
done
