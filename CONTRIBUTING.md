# Contributing to Email Camp

Thanks for your interest in contributing! Here's how to get started.

## Getting Started

1. **Fork** the repository and clone it locally.
2. **Install dependencies**: Make sure you have Go 1.22+ and Docker installed.
3. **Set up environment**:
   ```bash
   cp .env.example .env
   docker compose up -d
   ```
4. **Run the server**:
   ```bash
   go run ./cmd/email-camp/main.go
   ```

## How to Contribute

### Reporting Bugs

- Check if an issue already exists before opening a new one.
- Include clear steps to reproduce the bug.
- Include Go version, OS, and any relevant logs.

### Suggesting Features

- Open an issue with a clear description of the feature and why it would be useful.
- Discuss the idea before implementing it to avoid wasted effort.

### Submitting a Pull Request

1. Create a new branch from `main`:
   ```bash
   git checkout -b feat/your-feature-name
   ```
2. Make your changes, following the existing code style.
3. Make sure the project compiles with no errors:
   ```bash
   go build ./...
   ```
4. Run any existing tests:
   ```bash
   go test ./...
   ```
5. Commit your changes with a clear, descriptive message using [Conventional Commits](https://www.conventionalcommits.org/):
   ```
   feat: add retry logic for failed deliveries
   fix: handle empty contacts list gracefully
   ```
6. Push your branch and open a Pull Request against `main`.

## Code Style

- Follow standard Go idioms and formatting (`go fmt`).
- Keep functions small and focused.
- Add comments to exported functions.
- Prefer `internal/` packages for business logic.

## Need Help?

Open an issue and we'll be happy to help!
