# Email Camp Web

Next.js admin dashboard for Email Camp.

See the [root README](../README.md) for setup, env vars, and deployment.

```bash
pnpm install
pnpm dev          # http://localhost:3000
```

API base URL (build-time):

```bash
# Local
NEXT_PUBLIC_API_URL=http://localhost:8085/api

# Production (behind Caddy)
NEXT_PUBLIC_API_URL=/api
```
