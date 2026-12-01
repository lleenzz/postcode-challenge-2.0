# Почта Премиум

Русский · [English](README.en.md)

**[Открыть демо](https://pochta-premium.tech/)** · [Калькулятор](https://pochta-premium.tech/calculator) · [Условия пилота](https://pochta-premium.tech/terms)

Прототип платной подписки Почты России. На сайте можно сравнить тарифы, рассчитать выгоду для своего набора услуг и оставить предзапись. Личный кабинет поддерживает оформление подписки, выбор категорий, демозаказы, баллы и семейный доступ. В корпоративном кабинете есть сотрудники, лимиты, счета и отчёты. Консультант отвечает по правилам продукта и по данным, доступным в текущем кабинете.

Оплата, цены услуг, скидки и бонусы демонстрационные. Для проверки используйте тестовые данные.

## Техническая документация

| Тема | Документ |
| --- | --- |
| Запуск, HTTPS, конфигурация и проверки | [Запуск и проверка](docs/STARTUP.md) |
| Компоненты, сети, API и хранилище | [Архитектура](docs/ARCHITECTURE.md) |
| Демо-аккаунты, seed, пользовательские сценарии | [Руководство и тестовые данные](docs/DEMO.md) |
| Формулы, цены услуг, контрольные корзины и сценарная экономика | [Расчёты калькулятора](docs/CALCULATOR.md) |
| Допущения пилота и границы работы функций | [Ограничения прототипа](docs/LIMITATIONS.md) |
| Версии, лицензии и инструменты проверки | [Зависимости](docs/DEPENDENCIES.md) |
| Машиночитаемый контракт и выкладка | [OpenAPI](docs/openapi.yaml) · [Эксплуатация](docs/OPERATIONS.md) |

Материалы исследования. [Бизнес-обоснование и экономическая модель пилота (PDF)](docs/references/business-case-and-economic-model.pdf) · [Опрос о подписке](docs/pochta_premium_econom.md)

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
    Landing --> Waitlist[Предзапись с отдельным согласием]
    Landing --> Checkout[Категории, места, цена и условия]
    Calculator --> Quote{Есть чистая выгода?}
    Quote -->|Да| Checkout
    Quote -->|Нет| Estimate[Результат расчёта]
    Checkout --> Payment[Тестовая оплата]
    Payment --> Period[Доступ и два бюджета на 30 дней]
    Period --> Personal[Демозаказы, выгода и баллы]
    Period --> Business[Лимиты компании, счета и отчёты]
```

[Бизнес-логика продукта](docs/BUSINESS_LOGIC.md) описывает цены и версии тарифов, расчёт скидок, жизненный цикл подписки, баллы и возвраты, семейный и корпоративный доступ, предзапись и логику консультанта.

## Стек и архитектура

| Слой | Технологии и назначение |
| --- | --- |
| Интерфейс | React 18, TypeScript, Vite, React Router, TanStack Query, Tailwind CSS, локальный шрифт Golos |
| API | Go, chi, pgx и zerolog. Здесь рассчитываются скидки, проверяются права и обрабатываются тестовые платежи |
| Хранилище | PostgreSQL 16 и миграции goose. Здесь хранятся версии тарифов, подписки, сессии, бюджеты и журналы операций |
| Консультант | Локальные ответы в Go и опциональный FastAPI-адаптер для GigaChat |
| Инфраструктура | Docker Compose, Caddy для HTTPS и маршрутизации, GitHub Actions для проверок и выкладки |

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

Запустите из корня репозитория с Docker Compose.

```bash
docker compose up --build
```

Миграции применяются автоматически. После импорта локального сертификата откройте [https://localhost:8443](https://localhost:8443). [Настройка HTTPS и проверка готовности](docs/STARTUP.md#локальный-https)

Демо-аккаунты создаются через `make seed` с паролем из `DEMO_PASSWORD`. [Команды и сценарии демо](docs/DEMO.md)

| Логин | Роль |
| --- | --- |
| `customer@example.invalid` | Клиент с активным тарифом прежней линейки и историей |
| `manager@example.invalid` | Администратор демо-компании |
| `employee@example.invalid` | Сотрудник демо-компании |

Для первого подключения нового тарифа создайте тестовый аккаунт. [План и состояние реализации](PLAN.md)
