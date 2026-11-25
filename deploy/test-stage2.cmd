@echo off
setlocal
pushd "%~dp0.." || exit /b 1
for /f %%i in ('powershell -NoProfile -Command "[guid]::NewGuid().ToString()"') do set "runid=%%i"
if not defined runid exit /b 1
set "project=premium-test-%runid%"
set "log=%TEMP%\%project%.log"
set "POSTGRES_USER=postpremium"
set "POSTGRES_DB=postpremium"
set "POSTGRES_PASSWORD=stage-two-fixture"
set "DEMO_PASSWORD=fixture-only-stage-two"
set "HTTPS_PORT=0"
if /i "%~1"=="lint" goto :lint
echo Testing in %project%. Log: %log%
call :test >"%log%" 2>&1
set "result=%errorlevel%"
if not "%result%"=="0" docker compose -p "%project%" logs --no-color backend migrate >>"%log%" 2>&1
docker rm -f "%project%-go" >nul 2>&1
docker compose -p "%project%" down -v >>"%log%" 2>&1
type "%log%"
echo Log: %log%
popd
exit /b %result%

:test
docker compose -p "%project%" up -d --build --wait --wait-timeout 240 || exit /b 1
docker compose -p "%project%" exec -T backend wget -qO- http://127.0.0.1:8080/readyz || exit /b 1
docker compose -p "%project%" stop backend || exit /b 1
docker compose -p "%project%" run --rm migrate migrate-down || exit /b 1
docker compose -p "%project%" run --rm migrate || exit /b 1
docker compose -p "%project%" run --rm -e DEMO_PASSWORD migrate seed || exit /b 1
docker compose -p "%project%" run --rm -e DEMO_PASSWORD migrate seed || exit /b 1
docker compose -p "%project%" start backend || exit /b 1
docker create --name "%project%-go" --mount "type=bind,source=%CD%,target=/src,readonly" -w /src/backend golang:1.26.11-bookworm sleep infinity || exit /b 1
docker network connect "%project%_database" "%project%-go" || exit /b 1
docker start "%project%-go" || exit /b 1
docker exec "%project%-go" go vet ./... || exit /b 1
docker exec -e DEMO_PASSWORD -e PGUSER=postpremium -e PGDATABASE=postpremium -e PGPASSWORD=stage-two-fixture -e PGHOST=postgres -e PGSSLMODE=disable -e AUTH_TEST_DATABASE_URL=sslmode=disable "%project%-go" go test -race -cover ./... || exit /b 1
echo Stage 2 Compose, migrations, seed, vet and race tests passed.
exit /b 0


:lint
echo Running Go and frontend linters. Log: %log%
call :lintchecks >"%log%" 2>&1
set "result=%errorlevel%"
docker image rm "%project%-frontend-lint" >nul 2>&1
type "%log%"
echo Log: %log%
popd
exit /b %result%

:lintchecks
docker run --rm --mount "type=bind,source=%CD%/backend,target=/src,readonly" -w /src golangci/golangci-lint:v2.11.4 golangci-lint run ./... || exit /b 1
docker build --target build -t "%project%-frontend-lint" frontend || exit /b 1
docker run --rm "%project%-frontend-lint" npm run lint || exit /b 1
echo Stage 2 Go and frontend linters passed.
exit /b 0
