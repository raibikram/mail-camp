# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-07-17

### Added
- Migrated from SQLite to PostgreSQL using GORM
- REST API with `POST /api/contacts`, `GET /api/contacts`, `POST /api/campaigns/send`
- `.env` support via `joho/godotenv` for configuration management
- Dead Letter Queue (DLQ) persisted to `failed_deliveries` table in Postgres
- `.gitignore`, `.env.example`, `CODE_OF_CONDUCT.md`, `CONTRIBUTING.md`, `LICENSE`, `CHANGELOG.md`
- Standard Go project layout (`cmd/`, `internal/`)

### Changed
- Replaced CSV-based contact loading with PostgreSQL database
- Hardcoded SMTP config replaced with environment variables
- `dlq.csv` replaced with `failed_deliveries` table in Postgres

### Removed
- `main.go`, `consumer.go`, `producer.go` (migrated to `internal/` packages)
- `emails.csv` dependency

## [0.1.0] - 2026-07-16

### Added
- Initial CLI-based bulk email sender
- CSV-based contact loading
- Producer-consumer pattern using Go channels and goroutines
- Worker pool for concurrent email sending
- Dead Letter Queue to `dlq.csv` for failed deliveries
- Mailpit integration for local email testing
- Docker Compose setup for Mailpit
