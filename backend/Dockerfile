# syntax=docker/dockerfile:1
# ── Stage 1: Build ──────────────────────────────────────────────────────────────
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Cache dependencies first
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build a statically linked binary
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /api ./cmd/api

# ── Stage 2: Runtime ─────────────────────────────────────────────────────────────
FROM scratch

# Copy CA certs so SMTP TLS works
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy binary and email template
COPY --from=builder /api /api
COPY --from=builder /app/templates /templates

EXPOSE 8080

ENTRYPOINT ["/api"]
