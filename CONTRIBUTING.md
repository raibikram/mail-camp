# Contributing

## Setup

1. Copy env files:

   ```bash
   cp backend/.env.example backend/.env
   # set JWT_SECRET (openssl rand -hex 32)
   ```

2. Start local infrastructure:

   ```bash
   docker compose -f deployments/docker-compose.dev.yml up -d
   ```

3. Run the API (from `backend/`):

   ```bash
   go run ./cmd/api
   ```

4. Run the admin UI (from `web/`):

   ```bash
   pnpm install && pnpm dev
   ```

## Guidelines

- Keep configuration in **`backend/.env` only** for local API runs.
- Deploy secrets live in **`deployments/.env`** (never commit).
- Schema changes belong in Go models + GORM AutoMigrate; do not duplicate DDL in `init.sql`.
- Prefer small, focused PRs with tests for new business logic.
