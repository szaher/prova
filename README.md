# AI Experiment Hub

Internal experiment control plane for AI initiatives. Makes AI experiments visible, comparable, and reviewable in one centralized portfolio.

## Overview

AI Experiment Hub provides a structured framework for managing AI experiments across the organization. It implements a registry-first approach where experiments are tracked from hypothesis through deployment decision, with evidence-based reviews and clear ownership.

**Core Capabilities:**
- Track experiments with hypotheses, metrics, and outcomes
- Record evidence artifacts (notebooks, datasets, model checkpoints)
- Manage spend and resource allocation
- Make data-driven decisions (Stop, Continue, Standardize, Productize)
- Integration with GitHub (PR tracking) and Jira (ticket linking)
- Automated notifications via Slack and email

## Architecture

### Backend
- **Language**: Go 1.22+
- **HTTP Router**: chi
- **Database Driver**: pgx (PostgreSQL)
- **Migrations**: golang-migrate
- **Authentication**: OIDC with session-based auth

### Frontend
- **Framework**: React 18
- **Language**: TypeScript 5.x
- **Build Tool**: Vite
- **Data Fetching**: TanStack Query
- **UI Components**: Ant Design 5.x

### Infrastructure
- **Database**: PostgreSQL 16
- **Container Orchestration**: OpenShift
- **GitOps**: Argo CD
- **Configuration**: Kustomize, Helm
- **Local Development**: Docker Compose

### Authorization
Three role-based access levels:
- **Admin**: Full access including user management
- **Editor**: Create and edit experiments
- **Viewer**: Read-only access

## Project Structure

```
aiexphub/
├── backend/
│   ├── cmd/
│   │   └── server/              # Server entrypoint and CLI commands
│   ├── internal/
│   │   ├── api/                 # HTTP handlers, middleware, router setup
│   │   ├── domain/              # Domain entities (Experiment, Hypothesis, etc.)
│   │   ├── service/             # Business logic layer
│   │   ├── store/
│   │   │   └── postgres/        # PostgreSQL data access layer
│   │   └── worker/              # Async notification worker
│   └── migrations/              # Database schema migrations
├── frontend/
│   └── src/                     # React SPA source code
├── deploy/
│   ├── docker-compose/          # Local development stack
│   ├── helm/                    # Helm charts for Kubernetes
│   └── kustomize/               # Kustomize overlays
└── specs/                       # Feature specifications
```

## Local Development Setup

### Prerequisites
- Go 1.22 or higher
- Node.js 20 or higher
- Docker and Docker Compose
- PostgreSQL 16 (via Docker)

### 1. Start Database

```bash
cd deploy/docker-compose
docker-compose up -d db
```

### 2. Run Database Migrations

```bash
cd backend
DATABASE_URL="postgres://aiexphub:aiexphub@localhost:5432/aiexphub?sslmode=disable" go run ./cmd/server migrate
```

### 3. Start Backend (Development Mode)

```bash
cd backend
DEV_MODE=true \
DATABASE_URL="postgres://aiexphub:aiexphub@localhost:5432/aiexphub?sslmode=disable" \
CORS_ORIGINS="http://localhost:5173" \
go run ./cmd/server
```

Backend runs on `http://localhost:8080` by default. In dev mode, authentication is bypassed and you're automatically authenticated as an admin user.

### 4. Start Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs on `http://localhost:5173` and proxies API requests to the backend.

### 5. Access the Application

Open `http://localhost:5173` in your browser. In development mode, you'll be auto-authenticated as an admin.

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DATABASE_URL` | Yes | - | PostgreSQL connection string |
| `DEV_MODE` | No | `false` | Enable development mode (bypass auth) |
| `CORS_ORIGINS` | No | - | Comma-separated allowed CORS origins |
| `PORT` | No | `8080` | HTTP server port |
| `STATIC_DIR` | No | - | Directory for serving static frontend files |
| `OIDC_ISSUER_URL` | Yes* | - | OIDC provider issuer URL |
| `OIDC_CLIENT_ID` | Yes* | - | OIDC client ID |
| `OIDC_CLIENT_SECRET` | Yes* | - | OIDC client secret |
| `SESSION_SECRET` | Yes* | - | Secret key for session encryption |
| `SLACK_ENABLED` | No | `false` | Enable Slack notifications |
| `SLACK_BOT_TOKEN` | No | - | Slack bot token (required if enabled) |
| `SLACK_DEFAULT_CHANNEL` | No | - | Default Slack channel for notifications |
| `EMAIL_ENABLED` | No | `false` | Enable email notifications |
| `SMTP_HOST` | No | - | SMTP server host |
| `SMTP_PORT` | No | `587` | SMTP server port |
| `SMTP_USERNAME` | No | - | SMTP authentication username |
| `SMTP_PASSWORD` | No | - | SMTP authentication password |
| `SMTP_FROM` | No | - | Email sender address |
| `DIGEST_SCHEDULE` | No | `0 9 * * MON` | Cron schedule for digest notifications |
| `GITHUB_WEBHOOK_SECRET` | No | - | GitHub webhook signature verification |
| `JIRA_WEBHOOK_SECRET` | No | - | Jira webhook signature verification |

\* Required in production; optional in development mode

## Running Tests

### Backend Tests

```bash
cd backend
go test ./...
```

### Frontend Tests

```bash
cd frontend
npm test
npm run lint
```

## Docker Compose Full Stack

To run the complete stack (database, backend, frontend) with Docker Compose:

```bash
cd deploy/docker-compose
docker-compose build
docker-compose up -d
```

Access the application at `http://localhost:8080`.

## Deployment

Production deployments use OpenShift with Argo CD for GitOps:

1. **Build**: Container images are built via CI/CD pipeline
2. **Configuration**: Environment-specific configs in `deploy/kustomize/overlays/`
3. **Deployment**: Argo CD syncs from Git to OpenShift cluster
4. **Helm Charts**: Alternative deployment via `deploy/helm/`

## Contributing

1. Create a feature branch from `main`
2. Make your changes following the code style guidelines
3. Run tests: `npm test && npm run lint`
4. Submit a pull request to `main`

## Specification Framework

This project uses SpecKit for feature specification and planning. Active specifications are in the `specs/` directory and follow the constitution defined in `.specify/memory/constitution.md`.

## License

Internal use only.
