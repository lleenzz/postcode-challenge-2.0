# Почта Премиум

Русский · [English](README.en.md)

**[Открыть демо](https://pochta-premium.tech/)** · [Калькулятор](https://pochta-premium.tech/calculator) · [Условия пилота](https://pochta-premium.tech/terms)

Прототип платной подписки Почты России. На сайте можно сравнить тарифы, рассчитать выгоду для своего набора услуг и оставить предзапись. Личный кабинет поддерживает оформление подписки, выбор категорий, демозаказы, баллы и семейный доступ. В корпоративном кабинете есть сотрудники, лимиты, счета и отчёты. Консультант отвечает по правилам продукта и по данным, доступным в текущем кабинете.

Оплата, цены услуг, скидки и бонусы демонстрационные. Для проверки используйте тестовые данные.

## Интерфейс

Скриншоты сделаны на локальном стенде с демоданными.

| Лендинг | Калькулятор |
| --- | --- |
| [![Главная страница Почты Премиум](docs/screenshots/landing.jpg)](docs/screenshots/landing.jpg) | [![Сравнение подписок на примере нескольких посылок](docs/screenshots/calculator.jpg)](docs/screenshots/calculator.jpg) |

| Личный кабинет | Корпоративный кабинет |
| --- | --- |
| [![Обзор личной подписки и выгоды](docs/screenshots/personal-cabinet.jpg)](docs/screenshots/personal-cabinet.jpg) | [![Обзор компании, лимитов и расходов](docs/screenshots/business-cabinet.jpg)](docs/screenshots/business-cabinet.jpg) |

[<img src="docs/screenshots/consultant-mobile.jpg" alt="Мобильный чат консультанта" width="220">](docs/screenshots/consultant-mobile.jpg)

## Как работает продукт

```mermaid
flowchart LR
    Landing[Лендинг] --> Calculator[Калькулятор выгоды]
    Landing --> Waitlist[Предзапись с согласием]
    Calculator --> Quote{Есть чистая выгода?}
    Quote -->|Да| Checkout[Категории, места, цена и условия]
    Quote -->|Нет| Estimate[Оценка без предложения оформить]
    Checkout --> Payment[Тестовая оплата]
    Payment --> Period[Доступ и два бюджета на 30 дней]
    Period --> Personal[Демозаказы, выгода и баллы]
    Period --> Business[Лимиты компании, счета и отчёты]
```

[Бизнес-логика продукта](docs/BUSINESS_LOGIC.md) описывает цены и версии тарифов, расчёт скидок, жизненный цикл подписки, баллы и возвраты, семейный и корпоративный доступ, предзапись и логику консультанта.

```mermaid
flowchart LR
    Browser[Браузер] -->|HTTPS| Caddy[Caddy]
    Caddy --> Web[React и TypeScript]
    Caddy -->|/api и проверки готовности| API[Go API]
    API --> DB[(PostgreSQL 16)]
    Migrate[Миграции goose] --> DB
    API -.->|Ограниченный контекст| AI[FastAPI, профиль ai]
    AI -.-> GigaChat[GigaChat]
```

## Локальный запуск

Нужен Docker с плагином Compose. Запустите Compose из корня репозитория.

```bash
docker compose up --build
```

Откройте [https://localhost:8443](https://localhost:8443). Миграции применяются автоматически. Для браузера импортируйте локальный корневой сертификат Caddy в отдельный тестовый профиль. Caddy хранит его в `tmpfs` и при пересоздании контейнера выпускает новый. Команды ниже выгружают сертификат и проверяют готовность API.

```bash
caddy_ca=$(mktemp)
docker compose exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > "$caddy_ca"
curl --fail --cacert "$caddy_ca" https://localhost:8443/readyz
```

Настройки порта и локальной базы перечислены в [`.env.example`](.env.example). Для переопределения значений скопируйте этот файл в `.env`.

### Демо-аккаунты

Задайте локальный пароль длиной от 12 символов и заполните тестовую базу в другом терминале Bash.

```bash
read -rsp 'Пароль для демо-аккаунтов: ' DEMO_PASSWORD
export DEMO_PASSWORD
make seed
unset DEMO_PASSWORD
```

| Логин | Роль |
| --- | --- |
| `customer@example.invalid` | Клиент с активным тарифом прежней линейки и историей |
| `manager@example.invalid` | Администратор демо-компании |
| `employee@example.invalid` | Сотрудник демо-компании |

Для первого подключения «Старта», «Премиума» или «Семьи» зарегистрируйте новый тестовый аккаунт и откройте нужный тариф на лендинге или в калькуляторе. [Пошаговое демо](docs/DEMO.md)

### Консультант

Базовый запуск включает локальные ответы и калькулятор. Для опциональной классификации через GigaChat настройте `GIGACHAT_AUTH_KEY`, `GIGACHAT_SCOPE` и при необходимости `GIGACHAT_CA_BUNDLE` в `.env`, затем используйте профиль `ai`.

```bash
docker compose -f docker-compose.yml -f docker-compose.ai.yml --profile ai up --build
```

Персональные данные, номера операций и значения расходов обрабатываются в Go API. [Настройка и эксплуатация](docs/OPERATIONS.md) · [Методика проверки консультанта](docs/consultation-evaluation.md)

## Проверки и документация

Для локальных проверок используются Go `1.26.11`, `golangci-lint` `v2.11.4` и Node.js `24`.

```bash
npm ci --prefix frontend
make lint test
```

Браузерные тесты запускаются из каталога `frontend` на работающем стенде.

```bash
npx playwright install chromium
npm run test:e2e -- --project=desktop consultation.spec.cjs
```

Проект `mobile` проверяет мобильный вариант. Переменная `CABINET_TEST_URL` задаёт адрес стенда. Скрипт `bash deploy/test-e2e.sh full` запускается с чистым выделенным Compose-проектом и пересоздаёт его тома между наборами тестов.

- [Бизнес-логика и правила продукта](docs/BUSINESS_LOGIC.md)
- [OpenAPI](docs/openapi.yaml) и [формулы сценарной модели](docs/CALCULATOR.md)
- [Выкладка, резервное копирование, SMTP и интеграции](docs/OPERATIONS.md)
- [План и состояние реализации](PLAN.md)
