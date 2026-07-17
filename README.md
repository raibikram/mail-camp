# 📧 Email Camp

A lightweight, self-hosted email campaign tool — built with Go and Next.js.

---

## Architecture

```
email-camp/
├── .github/workflows/deploy.yml   # CI/CD: build → test → Docker push → SSH deploy
├── backend/                       # Go API (layered clean architecture)
│   ├── cmd/api/                   # Entrypoint — wires all dependencies
│   ├── cmd/generate-token/        # CLI: mint a JWT for the admin dashboard
│   ├── configs/                   # Env-backed config struct
│   ├── internal/
│   │   ├── handler/               # HTTP layer
│   │   ├── middleware/            # JWT auth + structured HTTP logger
│   │   ├── model/                 # Domain entities (Contact, FailedDelivery)
│   │   ├── repository/            # GORM data access (Postgres)
│   │   └── service/               # Business logic + mailer worker pool
│   └── Dockerfile                 # Multi-stage scratch image
├── web/                           # Next.js 16 admin dashboard
│   ├── src/
│   │   ├── app/                   # Routes: /, /contacts, /campaigns, /login
│   │   ├── components/            # Shadcn UI components
│   │   └── hooks/                 # TanStack Query mutations & queries
│   └── Dockerfile                 # Multi-stage standalone image
└── deployments/
    ├── docker-compose.yml         # All services: Postgres, Mailpit, Backend, Web, Caddy
    ├── caddy/Caddyfile            # Zero-config TLS reverse proxy
    └── postgres/init.sql          # DB schema bootstrap
```

---

## Quick Start (Local Dev)

### Prerequisites
- Go 1.21+, Node 20+, pnpm, Docker

### 1. Start infrastructure

```bash
cd deployments
docker compose up -d postgres mailpit
```

### 2. Run the backend

```bash
cd backend
cp .env.example .env   # edit DATABASE_URL, JWT_SECRET, etc.
go run ./cmd/api
```

### 3. Generate an admin token

```bash
cd backend
go run ./cmd/generate-token
# → copy the printed JWT
```

### 4. Run the frontend

```bash
cd web
pnpm install
pnpm dev
# Open http://localhost:3000/login and paste your token
```

Mailpit UI is available at **http://localhost:8026** — all outbound emails land here in dev.

---

## Production Deployment

### Environment Variables (backend)

| Variable | Default | Description |
|---|---|---|
| `DATABASE_URL` | (postgres local) | PostgreSQL DSN |
| `SMTP_HOST` | `localhost` | SMTP server hostname |
| `SMTP_PORT` | `1025` | SMTP server port |
| `SENDER_EMAIL` | `noreply@email-camp.io` | From address |
| `JWT_SECRET` | `change-me-in-production` | **Must be set in prod** |
| `SERVER_ADDR` | `:8080` | HTTP listen address |

### Docker Compose (all services)

```bash
cd deployments
JWT_SECRET=your-secret docker compose up -d
```

Caddy handles TLS automatically — update `Caddyfile` with your domain.

### GitHub Actions CI/CD

Required repository secrets:

| Secret | Description |
|---|---|
| `SSH_HOST` | Server IP or hostname |
| `SSH_USER` | SSH username |
| `SSH_PRIVATE_KEY` | Private key for SSH access |
| `DEPLOY_PATH` | Absolute path to the repo on server |

Push to `main` → tests run → Docker images pushed to GHCR → SSH deploy.

---

## API Reference

Swagger UI: `http://localhost:8080/swagger/index.html`

All `/api/*` endpoints require `Authorization: Bearer <token>`.

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/contacts` | List all contacts |
| `POST` | `/api/contacts` | Add a contact |
| `POST` | `/api/contacts/import` | Import contacts from CSV |
| `POST` | `/api/campaigns/send` | Trigger campaign (async) |

---

## License

MIT
