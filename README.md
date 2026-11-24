# Почта Премиум

Прототип подписки Почты России.

```sh
docker compose up --build
```

Главная страница доступна по адресу `https://localhost:8443`. Caddy выпускает
локальный сертификат. Для браузерной проверки импортируйте корневой сертификат
Caddy в отдельный профиль браузера.

```sh
docker compose exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > ./caddy-local.crt
curl --cacert ./caddy-local.crt https://localhost:8443/healthz
curl --cacert ./caddy-local.crt https://localhost:8443/readyz
```

Caddy направляет проверки и запросы к `/api/auth/` и `/api/companies/` в Go API. Страницы обслуживает фронтенд React.
API подключается к PostgreSQL по закрытой сети. Compose применяет миграции
goose перед запуском API. Варианты локальных настроек указаны в
[`.env.example`](.env.example). Caddy выпускает новый локальный сертификат при
перезапуске контейнера.

`make migrate` повторно применяет доступные миграции. Для заполнения локальной
базы демо-данными задайте отдельный демонстрационный пароль длиной от 12
символов и запустите `make seed` в Bash.

```sh
read -rsp 'Пароль для демо-аккаунтов: ' DEMO_PASSWORD
export DEMO_PASSWORD
make seed
unset DEMO_PASSWORD
```

- `customer@example.invalid` — клиент.
- `manager@example.invalid` — администратор демо-компании.
- `employee@example.invalid` — сотрудник демо-компании.

Команда также создаёт тарифы, бонусы и пример использования бонуса. Цены и
параметры бонусов помечены в БД как допущения.

Для локальной разработки установите зависимости через `npm ci` в каталоге
`frontend`, затем запустите `make lint test` из корня. Для lint требуются Go
1.26.11 и golangci-lint v2.11.4.

Контракт API описан в [OpenAPI](docs/openapi.yaml). Для регистрации, входа
и выхода сначала получите `GET /api/auth/csrf`, затем передайте полученный
токен в `X-CSRF-Token` вместе с cookie. Сессия действует 24 часа. Запрос
`POST /api/auth/logout` завершает все сессии текущего пользователя.

## Выкладка через GitHub Actions

Временный пайплайн GitHub проверяет pull request в `main` и запускает
выкладку через SSH после push в `main`. Задания идут в порядке
lint → test → security → build → deploy. Ветка этапа 0.5 также запускает
проверки и сборку при push.

На сервере `~/postpremium-stage0` содержит исходную выкладку и локальный
`.env`. Получатель релиза запускает `deploy/deploy.sh` под блокировкой.
Скрипт создаёт резервную копию PostgreSQL в `backups/`, загружает образы
с тегом коммита, применяет миграции и проверяет `/readyz` по HTTPS.
При ошибке запуска или проверки скрипт возвращается к предыдущим образам
и конфигурации. Схема базы остаётся на применённой версии миграций,
поэтому миграции должны сохранять обратную совместимость.

Среда GitHub `production` использует переменную `DEPLOY_SSH_TARGET`
с адресом `user@host` и два секрета: `DEPLOY_SSH_KEY` (отдельный ключ
выкладки) и `DEPLOY_KNOWN_HOSTS` (проверенный публичный ключ сервера в
формате known_hosts). Ограничьте среду веткой `main`. Серверный публичный
ключ выкладки в `authorized_keys` должен иметь префикс
`restrict,command="/home/morozzz/postpremium-stage0/receive-release.sh /home/morozzz/postpremium-stage0"`.
Сам `receive-release.sh` устанавливается из каталога `deploy/`.
