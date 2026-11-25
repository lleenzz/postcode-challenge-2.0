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

## Этап 2. Личная подписка

После `docker compose up --build` заполните демонстрационный каталог командой `make seed` с заданным `DEMO_PASSWORD`. Войдите в аккаунт и перейдите по ссылке «Моя подписка». Страница `/subscription` показывает цену из БД, условия, срок пробного периода и ограничения бонусов. Тестовый клиент из seed уже имеет действующую подписку. Для проверки первого оформления зарегистрируйте другого клиента.

API использует существующую cookie сессии. Запросите `GET /api/auth/csrf` и передайте полученный токен в `X-CSRF-Token` для POST. До оформления получите цену и версию условий из `GET /api/plans`. Отправьте их как `confirmed_price_minor` и `terms_version` вместе с `terms_accepted: true`, `plan_code: premium`, флагом `trial` и демонстрационным `payment_token`. Для оформления и учёта использования нужен `Idempotency-Key`. При сетевом повторе используйте исходный ключ. Все списки поддерживают `limit` (1–100) и `offset`. Журнал использования также принимает полуоткрытый интервал `from`–`to` в RFC 3339.

| Действие | Маршрут |
|---|---|
| Получить тариф и ограничения | `GET /api/plans` |
| Оформить или посмотреть подписку | `POST /api/subscription`, `GET /api/subscription` |
| Пауза, возобновление и отмена | `POST /api/subscription/pause`, `/resume`, `/cancel` относительно `/api/subscription` |
| История списаний | `GET /api/subscription/payments` |
| Каталог бонусов подписки | `GET /api/bonuses` |
| Активация и списание лимита | `POST /api/bonuses/{id}/activate`, `POST /api/bonuses/{id}/use` |
| История использования | `GET /api/usage` |

Планировщик запускается раз в минуту. Для обработки уже наступивших сроков вручную выполните `docker compose exec backend api process-due`. Параметры триала, паузы и повторов хранятся в `subscription_policy`. Допущения описаны в [решениях этапа 2](docs/stage2-decisions.md), тела запросов и ответов — в [OpenAPI](docs/openapi.yaml).

Миграция `00006_subscription.sql` расширяет исходную схему. В Compose сервис миграций создаёт учётные данные для `postpremium_api` в отдельном именованном томе. Сервер API читает их из тома, смонтированного только для чтения. Сохраняйте существующий том PostgreSQL при обновлении приложения.

Для стандартной проверки выполните `make lint test`. Интеграционные тесты используют `AUTH_TEST_DATABASE_URL`, указывающий на **отдельную** мигрированную и заполненную seed тестовую БД. В Windows `deploy\test-stage2.cmd` создаёт временный Compose-проект, проверяет сборку, готовность сервера, откат и повторное применение миграции, двойной seed и Go-тесты с детектором гонок. Результат сохраняется в журнале в `%TEMP%`.

Для отдельного прогона линтеров в Windows выполните `deploy\test-stage2.cmd lint`. Команда `make test-stage2` в CI проверяет порог покрытия домена 70%.
