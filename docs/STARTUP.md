# Запуск и проверка «Почты Премиум»

## Требования

Для запуска приложения достаточно Docker Engine с плагином Compose. Для первичной сборки нужен доступ к реестру базовых образов и репозиториям пакетов. Сборка Go, интерфейса и Caddy выполняется в контейнерах. Для проверки HTTPS нужен `curl`, для команды `make seed` — Make. Выполняйте команды из корня репозитория, если явно не указан другой каталог.

## Первый запуск

```bash
docker compose version
docker compose up --build
```

Для запуска в фоне с ожиданием готовности используйте `docker compose up --build -d --wait --wait-timeout 240`. PostgreSQL сначала проходит проверку готовности. Контейнер `migrate` применяет встроенные миграции goose и подготавливает роль API. После его успешного выхода запускается backend. Caddy начинает принимать запросы после запуска фронтенда и проверки готовности backend.

```bash
docker compose ps -a
docker compose logs --tail=80 migrate backend caddy
```

Ожидаемое состояние мигратора — `Exited (0)`. Сервисы `postgres`, `backend`, `frontend` и `caddy` продолжают работу. PostgreSQL хранит данные в томе `postgres-data`, а служебный пароль API передаётся через `runtime-auth`. [Основной файл Compose](../docker-compose.yml)

## Локальный HTTPS

Стенд доступен по адресу [https://localhost:8443](https://localhost:8443). Caddy выпускает сертификат локального центра сертификации. Для ручной проверки импортируйте **корневой сертификат** в отдельный тестовый профиль браузера. Каталог Caddy размещён в `tmpfs`, поэтому после пересоздания контейнера выгрузите сертификат заново.

```bash
postpremium_ca=$(mktemp)
docker compose exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > "$postpremium_ca"
postpremium_url=https://localhost:8443
curl --fail --show-error --cacert "$postpremium_ca" "$postpremium_url/healthz"
curl --fail --show-error --cacert "$postpremium_ca" "$postpremium_url/readyz"
curl --fail --show-error --cacert "$postpremium_ca" "$postpremium_url/api/tariffs"
```

`/healthz` проверяет, что HTTP-процесс запущен. `/readyz` дополнительно проверяет подключение к PostgreSQL, возвращает HTTP 200 и `{"status":"ok"}` при готовности и HTTP 503 при недоступности БД. `/api/tariffs` возвращает текущие версии тарифов. Для функционального прогона откройте главную страницу и калькулятор. [Правила маршрутизации Caddy](../deploy/Caddyfile) · [Руководство и тестовые данные](DEMO.md)

## Настройки и изолированные стенды

Compose берёт локальные значения по умолчанию из конфигурации. Для явной настройки можно создать `.env` из шаблона, если локального файла ещё нет. Храните реальные ключи и пароли в настройках окружения. [Шаблон переменных](../.env.example)

| Настройка | Назначение |
| --- | --- |
| `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` | Начальная конфигурация PostgreSQL. При первом запуске она применяется к пустому тому |
| `HTTPS_PORT` | Порт на хосте. Например, `HTTPS_PORT=18443` публикует интерфейс по `https://localhost:18443` |
| `COMPOSE_PROJECT_NAME` | Имя Compose-проекта, из которого формируются имена контейнеров, сетей и томов |
| `DEMO_PASSWORD` | Пароль для создания фиктивных аккаунтов через `make seed` |
| `SMTP_*`, `PASSWORD_RESET_ORIGIN`, `PASSWORD_RESET_SECRET` | Настройки тестовой или рабочей почты для восстановления пароля |
| `CORP_WEBHOOK_URL`, `CORP_WEBHOOK_SECRET` | Необязательная отправка событий корпоративной интеграции |
| `GIGACHAT_AUTH_KEY`, `GIGACHAT_SCOPE`, `GIGACHAT_CA_BUNDLE` | Ключ, область доступа и путь к доверенному CA для опционального адаптера GigaChat |

Чтобы провести новый сценарий на другой базе, используйте отдельное имя проекта и свободный порт. Приведённые команды сохраняют выбранное окружение для запуска и последующих вызовов `docker compose` и `make seed` в той же оболочке.

```bash
export COMPOSE_PROJECT_NAME=postpremium-demo
export HTTPS_PORT=18443
docker compose up --build -d --wait --wait-timeout 240
```

`docker compose down` останавливает проект с сохранением данных. Для сброса специально выделенного тестового проекта можно выполнить `docker compose -p postpremium-demo down --volumes`. Ключ `--volumes` удаляет том PostgreSQL вместе с аккаунтами, подписками и историей в этом проекте.

## Опциональный консультант с GigaChat

Базовый запуск использует локальные ответы и серверный расчёт. Для дополнительной классификации задайте переменные GigaChat и запустите AI-профиль. Если провайдер требует отдельный доверенный сертификат, задайте абсолютный путь к CA-файлу.

```bash
docker compose -f docker-compose.yml -f docker-compose.ai.yml --profile ai up --build
```

Настройка SMTP для доставки кодов восстановления, корпоративного вебхука и серверного релиза описана в операционной документации. [Эксплуатация](OPERATIONS.md) · [Изоляция AI-адаптера](ARCHITECTURE.md#консультант)

## Линтеры и тесты

Версии инструментов, закреплённые в GitHub Actions — Go `1.26.11`, golangci-lint `v2.11.4`, Node.js `24`. Установите golangci-lint в `PATH` или передайте его путь через переменную Make `GOLANGCI_LINT`.

```bash
npm ci --prefix frontend
make lint test
```

`make lint` проверяет форматирование и анализ Go, ESLint и TypeScript. `make test` выполняет Go-тесты с детектором гонок и покрытием, а затем проверяет скрипты приёма релиза, резервного копирования и отката. Интеграционные тесты Go используют отдельную подготовленную PostgreSQL. Без `AUTH_TEST_DATABASE_URL` интеграционные сценарии, которым нужна база, пропускаются. [Подготовка тестовой БД](DEMO.md#интеграционные-тесты)

Браузерные тесты Playwright используют Chromium. Для прогона отдельного набора на работающем стенде задайте его URL.

```bash
npm exec --prefix frontend -- playwright install chromium
CABINET_TEST_URL=https://localhost:8443 npm run test:e2e --prefix frontend -- --project=desktop consultation.spec.cjs
```

`--project=mobile` использует мобильный профиль. Полный сценарий CI выполняет отдельно кабинеты и публичные страницы, диалоги консультанта и корпус формулировок. Команда `bash deploy/test-e2e.sh full` собирает отдельный Compose-проект и удаляет его тома между наборами. Перед запуском задайте ему отдельные `COMPOSE_PROJECT_NAME` и `HTTPS_PORT`. [Сценарии Playwright](../frontend/e2e/) · [Скрипт полного прогона](../deploy/test-e2e.sh)

## Диагностика запуска

| Симптом | Что проверить |
| --- | --- |
| Порт уже используется | Задайте свободный `HTTPS_PORT` и укажите его в браузере и `CABINET_TEST_URL` |
| Браузер сообщает о недоверенном сертификате | Получите корневой сертификат из работающего Caddy и обновите импорт в тестовом профиле |
| `/readyz` возвращает 503 | Проверьте `docker compose ps -a` и логи PostgreSQL, мигратора и backend |
| Сборка останавливается на загрузке пакетов | Проверьте DNS, доступ Docker к реестру образов и индексам npm, Go или Alpine |
| Демо-логин возвращает ошибку | Проверьте, что seed выполнен в том же Compose-проекте и используется пароль, заданный при первом создании аккаунтов |
| Консультант отвечает только локально | Проверьте запуск AI-профиля, настройки ключа и сертификата и доступность API провайдера |
