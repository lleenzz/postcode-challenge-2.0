# Зависимости и инструменты «Почты Премиум»

Версии ниже взяты из файлов конкретного прототипа. Для Go граф задают `go.mod` и `go.sum`, для интерфейса — `package.json` и `package-lock.json`, для AI-сервиса — `requirements.txt`. Точные образы сборки и запуска закреплены в Dockerfile по SHA-256.

## Backend

| Библиотека | Версия | Лицензия | Назначение |
| --- | --- | --- | --- |
| `github.com/go-chi/chi/v5` | 5.1.0 | MIT | Маршрутизация HTTP и цепочки middleware |
| `github.com/jackc/pgx/v5` | 5.12.0 | MIT | Подключение и пул PostgreSQL, транзакции, параметризованные запросы |
| `github.com/pressly/goose/v3` | 3.29.0 | MIT | Применение миграций PostgreSQL из бинарника API |
| `github.com/rs/zerolog` | 1.34.0 | MIT | Структурированное логирование Go |
| `golang.org/x/crypto` | 0.58.0 | BSD-3-Clause | Хеширование паролей Argon2id |

`go.mod` объявляет Go 1.26. Docker и GitHub Actions используют Go 1.26.11. Транзитивные модули включают `puddle/v2`, `pgpassfile`, `pgservicefile`, `x/sync`, `x/sys` и `x/text`. [Версии модулей](../backend/go.mod) · [Контрольные суммы](../backend/go.sum) · [Dockerfile Go](../backend/Dockerfile)

## Frontend

| Пакет | Версия из lockfile | Лицензия | Назначение |
| --- | --- | --- | --- |
| `react`, `react-dom` | 18.3.1 | MIT | Компоненты, состояния и рендеринг |
| `react-router-dom` | 7.18.6 | MIT | Маршруты SPA и переходы между страницами |
| `@tanstack/react-query` | 5.108.4 | MIT | Загрузка и кеширование ответов API |
| `@fontsource-variable/golos-text` | 5.3.0 | OFL-1.1 | Локальные файлы шрифта Golos Text |
| `lucide-react` | 1.77.0 | ISC | Иконки на экранах приложения |
| `react-imask` | 7.6.1 | MIT | Маски ввода |
| `sass` | 1.108.2 | MIT | Компиляция SCSS компонентов |
| `tailwindcss`, `@tailwindcss/vite` | 4.3.5 | MIT | Утилиты и обработка CSS |
| `vite`, `@vitejs/plugin-react` | 6.4.5 / 4.4.1 | MIT | Сборка статического интерфейса и React-интеграция |
| `typescript` | 5.9.3 | Apache-2.0 | Проверка типов и компиляция |
| `@types/react`, `@types/react-dom` | 18.3.31 / 18.3.7 | MIT | Декларации типов React |
| `eslint`, `typescript-eslint` | 9.39.5 / 8.74.0 | MIT | Статическая проверка исходников |
| `@playwright/test` | 1.62.1 | Apache-2.0 | Сквозные сценарии Chromium |

Node.js 24 устанавливает зависимости командой `npm ci` из lockfile. После `npm run build` Caddy раздаёт статический `dist`. Node.js, линтеры и браузерные тесты используются при сборке и проверке. Шрифты входят в статические ресурсы. [Манифест npm](../frontend/package.json) · [Lockfile с версиями, лицензиями и integrity](../frontend/package-lock.json) · [Сборка интерфейса](../frontend/Dockerfile)

## Опциональный AI-сервис

| Компонент | Версия | Назначение |
| --- | --- | --- |
| Python | 3.12 | Среда исполнения адаптера |
| FastAPI | 0.162.5 | Внутренний HTTP-интерфейс |
| Uvicorn | 0.54.0 | ASGI-сервер |
| Pydantic / Pydantic Core | 2.14.4 / 2.50.5 | Типы и проверка структуры запроса |
| Starlette / AnyIO | 1.7.0 / 4.16.0 | ASGI-слой и асинхронный ввод-вывод |
| GigaChat | Внешний HTTPS API, настройки области доступа в окружении | Опциональная классификация обращений консультанта |

В `requirements.txt` также закреплены `annotated-doc`, `annotated-types`, `click`, `exceptiongroup` с условием для Python до 3.11, `h11`, `idna`, `opentelemetry-api`, `typing-inspection` и `typing-extensions`. Этот набор устанавливается только при сборке AI-сервиса. [Полный список пакетов Python](../ai-service/requirements.txt) · [Dockerfile AI-сервиса](../ai-service/Dockerfile) · [Параметры подключения](OPERATIONS.md#gigachat)

## Инфраструктура и проверки

| Компонент | Закрепление | Назначение |
| --- | --- | --- |
| PostgreSQL | 16.16 на Alpine 3.24, образ по digest | Основная БД |
| Caddy | 2.11.9 Alpine по digest, бинарник из закреплённой ревизии Go | HTTPS, прокси и статический интерфейс |
| Docker Compose | Файлы Compose в репозитории | Запуск сервисов, тома, сети и проверка готовности |
| golangci-lint | v2.11.4 в GitHub Actions | Анализ Go |
| Gitleaks | v8.24.2 по digest в GitHub Actions | Поиск секретов в отслеживаемых исходниках |
| go-licenses, gosec, govulncheck | v2.0.1, v2.30.0, v1.10.0 в GitHub Actions | Лицензии Go, анализ исходников и уязвимости модулей |
| Trivy | 0.76.2 по digest | Проверка релизных контейнеров на HIGH и CRITICAL до публикации |

В трёх runtime-образах Caddy, frontend и PostgreSQL Dockerfile требует `libcrypto3` и `libssl3` от `3.5.9-r2`, а для PostgreSQL также `libxml2` от `2.13.9-r5`. Версия системного пакета в конкретном образе зависит от доступной версии в закреплённой ветке Alpine при сборке. [Образ входного Caddy](../deploy/Dockerfile) · [Образ интерфейса](../frontend/Dockerfile) · [Образ PostgreSQL](../deploy/postgres/Dockerfile)

## Воспроизведение инвентаризации

```bash
(cd backend && go list -m all)
npm ci --prefix frontend
npm ls --all --prefix frontend
python3 scripts/check_frontend_licenses.py
```

Скрипт проверки лицензий читает npm lockfile, включая транзитивные и отладочные пакеты. CI также проверяет лицензии Go, запускает `npm audit`, проверки кода и сканирование готовых образов. Для проверки конкретного выпуска используйте те же ревизию Dockerfile и архитектуру образа, что у выпуска. [Проверка лицензий npm](../scripts/check_frontend_licenses.py) · [GitHub Actions](../.github/workflows/ci.yml) · [Проверка релизных образов](../deploy/check-release.sh)
