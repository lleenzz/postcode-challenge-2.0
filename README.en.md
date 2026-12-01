# Post Premium

[Русский](README.md) · English

**[Open the live demo](https://pochta-premium.tech/)** · [Savings calculator](https://pochta-premium.tech/calculator) · [Pilot terms](https://pochta-premium.tech/terms)

Post Premium is a prototype of a paid Russian Post subscription. Visitors can compare plans, estimate savings based on their own usage, or join the waitlist. The personal dashboard supports checkout, discount categories, demo orders, points, and family access. The business dashboard covers staff, spending limits, invoices, and reports. The assistant answers questions about product rules and data available to the signed-in user.

Payments are simulated. Service prices, discounts, and benefits are pilot assumptions. Use test data when exploring the demo. The application UI is in Russian.

## Technical documentation

The project documents are in Russian.

| Topic | Document |
| --- | --- |
| Setup, local HTTPS, configuration, and checks | [Setup guide](docs/STARTUP.md) |
| Components, networking, API, and storage | [Architecture](docs/ARCHITECTURE.md) |
| Seed data, test accounts, and walkthroughs | [User guide and test data](docs/DEMO.md) |
| Calculator formulas, sample baskets, and economics | [Calculator](docs/CALCULATOR.md) |
| Pilot assumptions and feature boundaries | [Prototype limitations](docs/LIMITATIONS.md) |
| Versions, licenses, and verification tools | [Dependencies](docs/DEPENDENCIES.md) |
| API contract and deployment | [OpenAPI](docs/openapi.yaml) · [Operations](docs/OPERATIONS.md) |

Research materials. [Pilot business case and economic model (PDF)](docs/references/business-case-and-economic-model.pdf) · [Subscription survey](docs/pochta_premium_econom.md)

## Screenshots

Captured on a local instance with demo data.

| Landing page | Savings calculator |
| --- | --- |
| [![Post Premium home page](docs/screenshots/landing.jpg)](docs/screenshots/landing.jpg) | [![Plan comparison for a sample parcel basket](docs/screenshots/calculator.jpg)](docs/screenshots/calculator.jpg) |

| Personal dashboard | Business dashboard |
| --- | --- |
| [![Personal subscription and savings overview](docs/screenshots/personal-cabinet.jpg)](docs/screenshots/personal-cabinet.jpg) | [![Company, spending limits, and expenses overview](docs/screenshots/business-cabinet.jpg)](docs/screenshots/business-cabinet.jpg) |

[<img src="docs/screenshots/consultant-mobile.jpg" alt="Assistant chat on mobile" width="220">](docs/screenshots/consultant-mobile.jpg)

## How it works

```mermaid
flowchart LR
    Landing[Landing page] --> Calculator[Savings calculator]
    Landing --> Waitlist[Waitlist with consent]
    Landing --> Checkout[Categories, seats, price, and terms]
    Calculator --> Quote{Positive net savings?}
    Quote -->|Yes| Checkout
    Quote -->|No| Estimate[Estimate]
    Checkout --> Payment[Simulated payment]
    Payment --> Period[Access and two budgets for 30 days]
    Period --> Personal[Demo orders, savings, and points]
    Period --> Business[Company limits, invoices, and reports]
```

The [product business rules](docs/BUSINESS_LOGIC.md) document covers plan versions and pricing, discounts, the subscription lifecycle, points and refunds, family and company access, the waitlist, and the assistant. The detailed document is in Russian.

## Stack and architecture

| Layer | Technologies and responsibilities |
| --- | --- |
| Web | React 18, TypeScript, Vite, React Router, TanStack Query, Tailwind CSS, locally hosted Golos font |
| API | Go, chi, pgx, and zerolog for discount calculations, access control, and simulated payments |
| Data | PostgreSQL 16 and Goose migrations for plan versions, subscriptions, sessions, budgets, and operation history |
| Assistant | Local answers in Go and an optional FastAPI adapter for GigaChat |
| Infrastructure | Docker Compose, Caddy for HTTPS and routing, and GitHub Actions for checks and deployment |

```mermaid
flowchart LR
    Browser[Browser] -->|HTTPS| Caddy[Caddy]
    Caddy --> Web[React and TypeScript]
    Caddy -->|/api and health checks| API[Go API]
    API --> DB[(PostgreSQL 16)]
    Migrate[Goose migrations] --> DB
    API -.->|Restricted context| AI[FastAPI, ai profile]
    AI -.-> GigaChat[GigaChat]
```

## Run locally

With Docker Compose installed, run this from the repository root.

```bash
docker compose up --build
```

Compose applies migrations automatically. Once you import the local certificate, open [https://localhost:8443](https://localhost:8443). [Local HTTPS and readiness checks](docs/STARTUP.md#локальный-https)

`make seed` creates the demo accounts using the password in `DEMO_PASSWORD`. [Seed commands and walkthroughs](docs/DEMO.md)

| Email | Role |
| --- | --- |
| `customer@example.invalid` | Customer with an active legacy plan and usage history |
| `manager@example.invalid` | Demo company administrator |
| `employee@example.invalid` | Demo company employee |

For first-time checkout on a current plan, register a fresh test account. [Implementation plan and status](PLAN.md)
