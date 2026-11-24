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

Caddy направляет проверки в Go API и остальные запросы во фронтенд React.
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

Контракт API описан в [OpenAPI](docs/openapi.yaml).
