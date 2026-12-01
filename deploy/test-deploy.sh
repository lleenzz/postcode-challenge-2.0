#!/usr/bin/env bash
set -euo pipefail

deployer=$(dirname -- "$0")/deploy.sh
workdir=$(mktemp -d)
trap 'rm -rf -- "$workdir"' EXIT
export CALLS="$workdir/docker.log" PROBES="$workdir/probes"
export PATH="$workdir/bin:$PATH"

mkdir -p "$workdir/bin" "$workdir/server/previous" "$workdir/release"
ln -s "$workdir/server/previous" "$workdir/server/current"
printf '%040d\n' 1 > "$workdir/release/commit"

cat > "$workdir/bin/docker" <<'DOCKER'
#!/usr/bin/env bash
set -eu
if [[ $1 == image ]]; then
  [[ $2 == load && $3 == --input && -s $4 ]] || exit 2
  printf 'load %s\n' "$4" >> "$CALLS"
  exit
fi
[[ $1 == compose ]] || exit 2
shift
while [[ $1 == -* ]]; do
  if [[ $1 == -f ]]; then
    config=$2
  fi
  shift 2
done
printf '%s %s\n' "$1" "$config" >> "$CALLS"
case "$1" in
  pull) [[ ${FAIL_PULL:-0} == 0 ]] ;;
  up) ;;
  port) echo 127.0.0.1:8443 ;;
  exec)
    case "$3" in
      postgres)
        if [[ ${FAIL_DUMP:-0} == 1 ]]; then
          echo partial-backup
          exit 1
        fi
        echo database-backup
        ;;
      caddy) echo root-ca ;;
      *) exit 2 ;;
    esac
    ;;
  *) exit 2 ;;
esac
DOCKER
cat > "$workdir/bin/curl" <<'CURL'
#!/usr/bin/env bash
set -eu
[[ ${!#} == https://localhost:8443/readyz ]] || exit 2
if [[ ${FAIL_READY:-0} == 1 && ! -f $PROBES ]]; then
  touch "$PROBES"
  exit 1
fi
CURL
chmod +x "$workdir/bin/docker" "$workdir/bin/curl"

root="$workdir/server"
release="$workdir/release"
old_config="$root/previous/compose.release.yml"
new_config="$release/compose.release.yml"
assert_calls() { diff -u <(printf '%s\n' "$@") "$CALLS"; }

if FAIL_PULL=1 bash "$deployer" "$root" "$release" registry; then
  echo 'Registry pull failure should stop deployment' >&2
  exit 1
fi
assert_calls "exec $old_config" "pull $new_config"
test "$(readlink "$root/current")" = "$root/previous"

: > "$CALLS"
if FAIL_READY=1 bash "$deployer" "$root" "$release" registry; then
  echo 'Readiness failure should end in rollback and a failed job' >&2
  exit 1
fi
assert_calls "exec $old_config" "pull $new_config" "up $new_config" \
  "port $new_config" "exec $new_config" "up $old_config" "port $old_config" "exec $old_config"
test "$(readlink "$root/current")" = "$root/previous"
grep -q 'rollback$' "$root/deployments.log"

: > "$CALLS"
bash "$deployer" "$root" "$release" registry
assert_calls "exec $old_config" "pull $new_config" "up $new_config" "port $new_config" "exec $new_config"
test "$(readlink "$root/current")" = "$release"
grep -q ' deployed$' "$root/deployments.log"

# A failed dump must neither publish a partial file nor rotate a previous backup.
for _ in {1..4}; do
  bash "$deployer" "$root" "$release" registry
done
shopt -s nullglob
backups=("$root"/backups/deploy-*.dump)
test "${#backups[@]}" -eq 7
printf 'pre-upgrade backup\n' > "$root/backups/20261130T180000Z-legacy"
: > "$CALLS"
if FAIL_DUMP=1 bash "$deployer" "$root" "$release" registry; then
  echo 'A partial dump must abort deployment' >&2
  exit 1
fi
assert_calls "exec $new_config"
diff -u <(printf '%s\n' "${backups[@]}") <(printf '%s\n' "$root"/backups/deploy-*.dump)
partials=("$root"/backups/.partial-*)
test "${#partials[@]}" -eq 0

: > "$CALLS"
printf 'bundle\n' > "$release/images.tar.gz"
bash "$deployer" "$root" "$release" archive
assert_calls "exec $new_config" "load $release/images.tar.gz" "up $new_config" \
  "port $new_config" "exec $new_config"
test ! -e "${backups[0]}"
for backup in "${backups[@]:1}"; do
  test -s "$backup"
done
test -s "$root/backups/20261130T180000Z-legacy"
retained=("$root"/backups/deploy-*.dump)
test "${#retained[@]}" -eq 7
grep -qx 'database-backup' "${retained[-1]}"
test "$(stat -c '%a' "${retained[-1]}")" = 600
