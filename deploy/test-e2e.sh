#!/usr/bin/env bash
set -euo pipefail

mode=${1:?smoke or full required}
case "$mode" in
  smoke|full) ;;
  *) exit 2 ;;
esac
ca=$(mktemp)
cleanup() {
  rm -f -- "$ca"
  docker compose down --volumes
}
trap cleanup EXIT

run_scenarios() {
  local profile=$1 suite=$2 stable=0
  shift 2
  docker compose up --no-build -d --wait --wait-timeout 240
  docker compose exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > "$ca"
  for attempt in $(seq 1 30); do
    if curl --fail --silent --max-time 2 --cacert "$ca" https://localhost:"${HTTPS_PORT:-8443}"/readyz > /dev/null &&
       curl --fail --silent --max-time 2 --cacert "$ca" https://localhost:"${HTTPS_PORT:-8443}"/auth/register > /dev/null; then
      stable=$((stable + 1))
      if [[ $stable -eq 5 ]]; then break; fi
    else
      stable=0
    fi
    sleep 1
  done
  if [[ $stable -ne 5 ]]; then
    printf 'API and registration route did not stabilize for %s/%s\n' "$profile" "$suite" >&2
    return 1
  fi
  CABINET_TEST_URL="https://localhost:${HTTPS_PORT:-8443}" \
    npm run test:e2e --prefix frontend -- --project "$profile" --output "test-results/$profile-$suite" "$@"
  docker compose down --volumes
}

docker compose build
for profile in desktop mobile; do
  if [[ $mode == smoke ]]; then
    run_scenarios "$profile" cabinet cabinet.spec.cjs \
      --grep 'регистрация, подключение, активация бонуса, пауза и отмена|компания: сотрудник, лимит, расход, счёт и отчёт'
  else
    # The consultation quota is shared by the browser and API clients on this runner.
    run_scenarios "$profile" cabinet cabinet.spec.cjs public.spec.cjs
    run_scenarios "$profile" consultation consultation.spec.cjs
    run_scenarios "$profile" quality quality.spec.cjs
  fi
done
