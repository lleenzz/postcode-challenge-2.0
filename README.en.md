# Post Premium

[Русский](README.md) · English

**[Open the live demo](https://pochta-premium.tech/)** · [Savings calculator](https://pochta-premium.tech/calculator) · [Pilot terms](https://pochta-premium.tech/terms)

Post Premium is a prototype of a paid Russian Post subscription. Visitors can compare plans, estimate savings based on their own usage, or join the waitlist. The personal dashboard supports checkout, discount categories, demo orders, points, and family access. The business dashboard covers staff, spending limits, invoices, and reports. The assistant answers questions about product rules and data available to the signed-in user.

Payments are simulated. Service prices, discounts, and benefits are pilot assumptions. Use test data when exploring the demo. The application UI is in Russian.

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
    Calculator --> Quote{Positive net savings?}
    Quote -->|Yes| Checkout[Categories, seats, price, and terms]
    Quote -->|No| Estimate[Estimate without a purchase prompt]
    Checkout --> Payment[Simulated payment]
    Payment --> Period[Access and two budgets for 30 days]
    Period --> Personal[Demo orders, savings, and points]
    Period --> Business[Company limits, invoices, and reports]
```

The [product business rules](docs/BUSINESS_LOGIC.md) document covers plan versions and pricing, discounts, the subscription lifecycle, points and refunds, family and company access, the waitlist, and the assistant. The detailed document is in Russian.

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

Install Docker with the Compose plugin. Start Compose from the repository root.

```bash
docker compose up --build
```

Open [https://localhost:8443](https://localhost:8443). Compose applies migrations before starting the API. Import the Caddy root certificate into a separate browser profile for local testing. Caddy stores it in `tmpfs` and issues a new one when the container is recreated. The following commands export the certificate and check API readiness.

```bash
caddy_ca=$(mktemp)
docker compose exec -T caddy cat /state/data/caddy/pki/authorities/local/root.crt > "$caddy_ca"
curl --fail --cacert "$caddy_ca" https://localhost:8443/readyz
```

See [`.env.example`](.env.example) for database and port settings. Copy it to `.env` to override the defaults.

### Demo accounts

In a separate Bash terminal, choose a local password of at least 12 characters and seed the test database.

```bash
read -rsp 'Demo account password: ' DEMO_PASSWORD
export DEMO_PASSWORD
make seed
unset DEMO_PASSWORD
```

| Email | Role |
| --- | --- |
| `customer@example.invalid` | Customer with an active legacy plan and usage history |
| `manager@example.invalid` | Demo company administrator |
| `employee@example.invalid` | Demo company employee |

To try first-time checkout on Start, Premium, or Family, register a fresh test account and open that plan from the landing page or calculator. [Demo walkthrough in Russian](docs/DEMO.md)

### Assistant

The default stack includes local answers and the calculator. To enable optional GigaChat classification, set `GIGACHAT_AUTH_KEY`, `GIGACHAT_SCOPE`, and `GIGACHAT_CA_BUNDLE` when required in `.env`, then start the `ai` profile.

```bash
docker compose -f docker-compose.yml -f docker-compose.ai.yml --profile ai up --build
```

The Go API handles personal data, operation identifiers, and spending values. [Operations guide](docs/OPERATIONS.md) · [Assistant evaluation](docs/consultation-evaluation.md)

## Verification and documentation

Local checks use Go `1.26.11`, `golangci-lint` `v2.11.4`, and Node.js `24`.

```bash
npm ci --prefix frontend
make lint test
```

Run the browser tests from `frontend` while the app is running.

```bash
npx playwright install chromium
npm run test:e2e -- --project=desktop consultation.spec.cjs
```

Use the `mobile` project for the mobile viewport. Set `CABINET_TEST_URL` to target a different instance. Run `bash deploy/test-e2e.sh full` against a fresh, dedicated Compose project because it recreates the project's volumes between suites.

- [Product business rules](docs/BUSINESS_LOGIC.md)
- [OpenAPI](docs/openapi.yaml) and [economics model formulas](docs/CALCULATOR.md)
- [Deployment, backup and recovery, SMTP, and integrations](docs/OPERATIONS.md)
- [Implementation plan and status](PLAN.md)
