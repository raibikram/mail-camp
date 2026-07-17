# 📧 Email Camp

A lightweight, self-hosted email campaign tool built with Go. Send bulk emails to your contacts through a simple REST API, powered by PostgreSQL and GORM.

## Features

- 📬 **Campaign Sending** — Trigger bulk emails to all contacts via a single API call
- 👥 **Contact Management** — Add and list contacts via REST API
- ⚡ **Concurrent Workers** — Uses Go's goroutines and channels for fast, parallel email delivery
- 🗄️ **PostgreSQL** — Robust, production-ready database via GORM
- 💀 **Dead Letter Queue** — Failed deliveries are saved to a `failed_deliveries` table
- 🐳 **Docker Ready** — Postgres and Mailpit spin up instantly with Docker Compose

## Tech Stack

| Layer      | Technology                     |
|------------|-------------------------------|
| Language   | Go (1.22+)                    |
| HTTP       | Go `net/http` (stdlib)        |
| Database   | PostgreSQL via GORM           |
| SMTP       | Mailpit (local dev)           |
| Container  | Docker Compose                |

## Project Structure

```
email-camp/
├── cmd/
│   └── email-camp/
│       └── main.go          # Entry point
├── internal/
│   ├── campaign/
│   │   └── handler.go       # Campaign API handler
│   ├── contact/
│   │   ├── handler.go       # Contact API handler
│   │   ├── model.go         # Contact GORM model
│   │   └── repository.go    # Contact DB queries
│   ├── database/
│   │   └── db.go            # DB connection and migrations
│   └── mailer/
│       ├── producer.go      # Loads contacts from DB into channel
│       └── worker.go        # Worker pool for sending emails
├── email.tmpl               # Email template
├── .env.example             # Example environment variables
├── docker-compose.yml       # Docker services (Postgres + Mailpit)
└── go.mod
```

## Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) 1.22 or higher
- [Docker](https://www.docker.com/) and Docker Compose

### Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/raibikram/email-camp.git
   cd email-camp
   ```

2. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env if needed
   ```

3. **Start Docker services** (Postgres + Mailpit)
   ```bash
   docker compose up -d
   ```

4. **Run the server**
   ```bash
   go run ./cmd/email-camp/main.go
   ```

The server starts on `http://localhost:8080`. The database tables are created automatically on first run.

## API Endpoints

### Contacts

| Method | Endpoint         | Description          |
|--------|-----------------|----------------------|
| POST   | /api/contacts   | Add a new contact    |
| GET    | /api/contacts   | List all contacts    |

**Add a contact:**
```bash
curl -X POST http://localhost:8080/api/contacts \
  -H "Content-Type: application/json" \
  -d '{"name": "John Doe", "email": "john@example.com"}'
```

### Campaigns

| Method | Endpoint              | Description                       |
|--------|-----------------------|-----------------------------------|
| POST   | /api/campaigns/send   | Send emails to all contacts       |

**Send a campaign:**
```bash
curl -X POST http://localhost:8080/api/campaigns/send
```

## Email Template

Emails are rendered from `email.tmpl`. You can use the `{{.Name}}` and `{{.Email}}` template variables:

```
To: {{.Email}}
Subject: Hello, {{.Name}}

Hi {{.Name}},

Thanks,
The Email Camp team.
```

## Mailpit UI

While developing, open [http://localhost:8025](http://localhost:8025) in your browser to view all sent emails in a web UI.

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## Code of Conduct

Please read our [Code of Conduct](CODE_OF_CONDUCT.md) before contributing.

## License

This project is licensed under the MIT License — see the [LICENSE](LICENSE) file for details.
