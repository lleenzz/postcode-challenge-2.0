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

Caddy направляет проверки и запросы к `/api/auth/` в Go API. Страницы обслуживает фронтенд React.
API подключается к PostgreSQL по закрытой сети. Compose применяет миграции
goose перед запуском API. Варианты локальных настроек указаны в
[`.env.example`](.env.example). Caddy выпускает новый локальный сертификат при
перезапуске контейнера.

`make migrate` повторно применяет доступные миграции. На этапе 0 команда
`make seed` проверяет соединение с БД. Демо-данные появятся вместе с моделью
данных на этапе 1.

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
