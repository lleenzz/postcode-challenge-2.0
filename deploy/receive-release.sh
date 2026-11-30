#!/usr/bin/env bash
set -euo pipefail

root=${1:?existing deployment directory required}
umask 077
mkdir -p "$root/releases"
exec 9>"$root/deploy.lock"
flock -w 300 9

release=$(mktemp -d "$root/releases/release.XXXXXXXX")
# The bundle is only needed until Docker loads the images.
trap 'rm -f -- "$release/images.tar.gz"' EXIT
tar --extract --file - --directory "$release" --no-same-owner --no-same-permissions \
  commit docker-compose.yml compose.release.yml deploy/Caddyfile deploy/deploy.sh images.tar.gz
chmod 755 "$release" "$release/deploy"
chmod 644 "$release/deploy/Caddyfile"
bash "$release/deploy/deploy.sh" "$root" "$release"
