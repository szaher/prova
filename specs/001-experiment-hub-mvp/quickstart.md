# Quickstart: AI Experiment Hub MVP

## Prerequisites

- Go 1.22+
- Node.js 20+ and npm
- PostgreSQL 16 (local or containerized)
- Docker or Podman (for container builds)

## Local Development Setup

### 1. Database

```bash
# Start PostgreSQL (example with podman)
podman run -d --name aiexphub-db \
  -e POSTGRES_USER=aiexphub \
  -e POSTGRES_PASSWORD=localdev \
  -e POSTGRES_DB=aiexphub \
  -p 5432:5432 \
  postgres:16

# Enable pg_trgm extension (for duplicate detection)
psql -h localhost -U aiexphub -d aiexphub -c "CREATE EXTENSION IF NOT EXISTS pg_trgm;"
```

### 2. Backend

```bash
cd backend

# Install dependencies
go mod download

# Set environment variables
export DATABASE_URL="postgres://aiexphub:localdev@localhost:5432/aiexphub?sslmode=disable"
export OIDC_ISSUER_URL="https://your-idp.example.com"
export OIDC_CLIENT_ID="aiexphub-local"
export OIDC_CLIENT_SECRET="your-client-secret"
export SESSION_SECRET="local-dev-secret-min-32-chars-long"
export GITHUB_WEBHOOK_SECRET="github-webhook-secret"
export JIRA_WEBHOOK_SECRET="jira-webhook-secret"

# Run migrations
go run cmd/server/main.go migrate

# Start the server
go run cmd/server/main.go serve
# Backend available at http://localhost:8080
```

### 3. Frontend

```bash
cd frontend

# Install dependencies
npm install

# Set API proxy target
echo 'VITE_API_URL=http://localhost:8080' > .env.local

# Start dev server
npm run dev
# Frontend available at http://localhost:5173
```

### 4. Verify

1. Open http://localhost:5173 in a browser.
2. Authenticate via OIDC (or use dev bypass if configured).
3. Create a new experiment with required fields.
4. Verify it appears in the portfolio view.

## Running Tests

```bash
# Backend tests
cd backend && go test ./...

# Frontend tests
cd frontend && npm test
```

## Docker Compose (Recommended for Local Dev)

The fastest way to get everything running locally:

```bash
cd deploy/docker-compose

# Copy and configure environment
cp .env.example .env
# Edit .env with your OIDC provider details

# Start PostgreSQL + app
docker compose up -d

# Run migrations
docker compose exec app /app/server migrate

# App available at http://localhost:8080
```

To rebuild after code changes:

```bash
docker compose up -d --build app
```

To stop and clean up:

```bash
docker compose down        # stop containers, keep data
docker compose down -v     # stop containers, remove data
```

## Container Build

```bash
# Build multi-stage container (backend + frontend static assets)
podman build -f deploy/Containerfile -t aiexphub:dev .

# Run container locally
podman run -d --name aiexphub \
  -e DATABASE_URL="postgres://aiexphub:localdev@host.containers.internal:5432/aiexphub?sslmode=disable" \
  -e OIDC_ISSUER_URL="https://your-idp.example.com" \
  -e OIDC_CLIENT_ID="aiexphub-local" \
  -e OIDC_CLIENT_SECRET="your-client-secret" \
  -e SESSION_SECRET="local-dev-secret-min-32-chars-long" \
  -p 8080:8080 \
  aiexphub:dev
```

## Helm Chart Deployment

```bash
# Install with required secrets
helm install aiexphub deploy/helm/aiexphub \
  --namespace aiexphub --create-namespace \
  --set secrets.databaseUrl="postgres://user:pass@db-host:5432/aiexphub?sslmode=require" \
  --set secrets.oidcIssuerUrl="https://your-idp.example.com" \
  --set secrets.oidcClientId="aiexphub" \
  --set secrets.oidcClientSecret="your-secret" \
  --set secrets.sessionSecret="production-secret-min-32-chars-long"

# Or use an existing Kubernetes secret
helm install aiexphub deploy/helm/aiexphub \
  --namespace aiexphub --create-namespace \
  --set existingSecret="my-aiexphub-secret"

# With ingress enabled
helm install aiexphub deploy/helm/aiexphub \
  --namespace aiexphub --create-namespace \
  --set ingress.enabled=true \
  --set ingress.className=nginx \
  --set ingress.hosts[0].host=aiexphub.example.com \
  --set ingress.hosts[0].paths[0].path=/ \
  --set ingress.hosts[0].paths[0].pathType=Prefix \
  -f my-values.yaml

# Upgrade
helm upgrade aiexphub deploy/helm/aiexphub --namespace aiexphub -f my-values.yaml

# Uninstall
helm uninstall aiexphub --namespace aiexphub
```

## OpenShift Deployment

```bash
# Apply kustomize manifests
oc apply -k deploy/kustomize/overlays/dev

# Or via Argo CD
oc apply -f deploy/argocd/application.yaml
```

## Key Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| DATABASE_URL | Yes | PostgreSQL connection string |
| OIDC_ISSUER_URL | Yes | OIDC provider URL |
| OIDC_CLIENT_ID | Yes | OIDC client identifier |
| OIDC_CLIENT_SECRET | Yes | OIDC client secret |
| SESSION_SECRET | Yes | Secret for signing session JWTs (min 32 chars) |
| GITHUB_WEBHOOK_SECRET | No | HMAC secret for GitHub webhooks |
| JIRA_WEBHOOK_SECRET | No | HMAC secret for Jira webhooks |
| PORT | No | Server port (default 8080) |
| LOG_LEVEL | No | Logging level (default info) |
