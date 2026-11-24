#!/usr/bin/env bash
set -euo pipefail

root=${1:?existing deployment directory required}
umask 077
mkdir -p "$root/releases"
exec 9>"$root/deploy.lock"
flock -w 300 9

release=$(mktemp -d "$root/releases/release.XXXXXXXX")
tar --extract --file - --directory "$release" --no-same-owner --no-same-permissions \
  commit docker-compose.yml compose.release.yml deploy/Caddyfile deploy/deploy.sh images.tar.gz
chmod 755 "$release" "$release/deploy"
chmod 644 "$release/deploy/Caddyfile"
bash "$release/deploy/deploy.sh" "$root" "$release"
