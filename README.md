# Email Camp

Self-hosted email campaign tool — Go API + Next.js admin.

## Layout

```
email-camp/
├── backend/                 # Go API (single config: backend/.env)
│   ├── cmd/api/             # HTTP server entrypoint
│   ├── cmd/generate-token/  # Mint admin JWT
│   ├── configs/             # Env loading + validation
│   ├── internal/            # handlers, middleware, models, repos, services
│   ├── router/              # Route registration
│   ├── templates/           # Email templates (canonical)
│   └── docs/                # Generated Swagger
├── web/                     # Next.js 16 admin dashboard
├── deployments/             # Compose, Caddy, Postgres bootstrap
│   ├── docker-compose.dev.yml   # Local infra (Postgres + Mailpit)
│   ├── docker-compose.yml       # Full stack / production
│   └── .env.example             # Deploy secrets template
└── .github/workflows/       # CI → GHCR → SSH deploy
```

## Local development

### Prerequisites
Go 1.25+, Node 20+, pnpm, Docker

### 1. Infrastructure

```bash
docker compose -f deployments/docker-compose.dev.yml up -d
```

| Service  | Port |
|----------|------|
| Postgres | 5433 |
| Mailpit UI | 8026 |
| Mailpit SMTP | 1026 |

### 2. Backend

```bash
cd backend
cp .env.example .env
# set JWT_SECRET: openssl rand -hex 32
go run ./cmd/api
```

API: `http://localhost:8085`  ·  Health: `/healthz`  ·  Swagger: `/swagger/index.html`

### 3. Admin token

```bash
cd backend
go run ./cmd/generate-token
```

### 4. Frontend

```bash
cd web
pnpm install
pnpm dev
```

Open `http://localhost:3000/login` and paste the token.

## Production (Docker Compose)

```bash
cp deployments/.env.example deployments/.env
# set JWT_SECRET and domain-related vars

# Local build:
docker compose -f deployments/docker-compose.yml --env-file deployments/.env up -d --build

# Optional Mailpit SMTP sink:
docker compose -f deployments/docker-compose.yml --profile mail up -d
```

CI pushes images to GHCR and deploys with `BACKEND_IMAGE` / `WEB_IMAGE` set — Compose uses those images without rebuilding.

Update `deployments/caddy/Caddyfile` (`SITE_ADDRESS`) with your domain.

## API (JWT required on `/api/*`)

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/contacts` | List contacts |
| POST | `/api/contacts` | Add contact |
| POST | `/api/contacts/import` | Import CSV |
| POST | `/api/campaigns/send` | Start campaign (async; 409 if already running) |
| GET | `/healthz` | Liveness |
| GET | `/readyz` | Readiness (DB ping) |

## License

MIT
