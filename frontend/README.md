# Frontend «Почта Премиум»

Клиентская часть прототипа подписки «Почта Премиум». Дизайн, палитра и содержимое экранов предварительные: они будут дорабатываться после согласования бизнес-логики и макетов.

## Стек

- React 18 + TypeScript (strict) + Vite 6;
- React Router 7 — маршрутизация;
- TanStack Query — состояние сессии и запросы к API;
- SCSS и Tailwind CSS 4;
- локальный `@fontsource-variable/golos-text`;
- `react-imask` для маски телефона, `lucide-react` и локальные SVG-иконки.

## Запуск

Отдельно frontend:

```bash
cd frontend
npm ci
npm run dev
```

Vite слушает `127.0.0.1`. Для реального сценария авторизации используйте общий запуск: серверная сессия хранится в `Secure` cookie, а API проксируется Caddy.

Весь проект через Docker Compose из корня репозитория:

```bash
docker compose up --build
```

Локальный адрес Caddy — `https://localhost:8443`. Серверный релиз использует
`https://95.140.148.2`. [Настройка выкладки](../README.md#выкладка-через-github-actions)

## Структура

```text
src/
├── api/auth.ts                 API-клиент авторизации
├── assets/icons/               локальные SVG-иконки
├── components/                 переиспользуемые UI-компоненты
│   ├── Header/                 глобальная навигация
│   └── routing/ProtectedRoute  защита приватных маршрутов
├── pages/
│   ├── Auth/                   вход, регистрация, восстановление пароля
│   ├── Landing/, Calculator/   публичные временные страницы
│   ├── Profile/, Business/     личный и корпоративный кабинеты
│   └── shared/                 общие layouts и заглушки
├── App.tsx                     дерево маршрутов
├── App.scss                    глобальные стили и токены
└── tailwind.css                привязка Tailwind к токенам
```

## UI и стили

Доступны компоненты: `Button`, `Input`, `Checkbox`, `Toggle`, `Dropdown`, `DatePicker`, `TextArea`, `Tabs`, `Pagination`, `FAQ`, `Header` и `ProtectedRoute`.

Глобальные стили находятся в `src/App.scss`; шрифт — Golos Text. Основные CSS-переменные: `--TBlue`, `--TBlack`, `--TWhite`, `--TGray`, `--TSand`, `--TCream`, `--TRed`, `--TGreen`. Зелёный предназначен для успешных функциональных состояний.

`Header` общий для лендинга, калькулятора и кабинетов: в нём есть бренд, ссылки «Главная» и «Калькулятор», а также кнопка входа либо личного кабинета по состоянию сессии. При прокрутке Header становится полупрозрачным с blur-эффектом.

`CabinetLayout` отделяет глобальную навигацию от внутренней: на desktop использует sidebar, на планшетах и мобильных — горизонтальную прокручиваемую навигацию. Контент разделов рендерится через `Outlet`.

## Маршруты

| Раздел | Маршруты |
| --- | --- |
| Публичные | `/`, `/calculator`, `/ui-showcase` |
| Авторизация | `/auth/login`, `/auth/register`, `/auth/forgot-password`, `/auth/reset-password` |
| Личный кабинет | `/profile`, `/profile/subscription`, `/profile/benefits`, `/profile/history`, `/profile/payments`, `/profile/settings` |
| Корпоративный кабинет | `/business` и подразделы `subscription`, `company`, `employees`, `limits`, `invoices`, `reports`, `settings` |

Маршруты `/profile/*` и `/business/*` защищены `ProtectedRoute`: при отсутствии сессии пользователь перенаправляется на страницу входа.

## Авторизация и сессия

`src/api/auth.ts` использует существующие API:

- `GET /api/auth/csrf`;
- `POST /api/auth/register`;
- `POST /api/auth/login`;
- `GET /api/auth/session`;
- `POST /api/auth/logout`.

Для POST-запросов сначала запрашивается CSRF-токен. Cookie отправляются только на same-origin запросах. После входа пользователь переходит в личный кабинет; после выхода в настройках кеш TanStack Query для `session` очищается и выполняется переход на `/auth/login`.

## Что уже есть и ограничения

Реализованы базовые формы авторизации, проверка сессии, logout, глобальная и внутренняя навигация, адаптивные layouts и UI Showcase.

Лендинг, калькулятор, разделы личного и корпоративного кабинетов пока являются заглушками. Подписки, бонусы, платежи, расчёт выгоды, корпоративные данные и полноценные сценарии поддержки ещё не подключены: для них нужны следующие API и согласованная бизнес-логика.
