# Quickstart: Platform V2 Uplift

**Feature**: 002-platform-v2-uplift

## Prerequisites

- Go 1.22+ with `GOTOOLCHAIN=auto`
- Node.js 20+ with npm
- Docker and Docker Compose
- PostgreSQL 16 (via Docker Compose)

## Local Development Setup

### 1. Start database

```bash
cd deploy/docker-compose
docker-compose up -d db
```

### 2. Run migrations

```bash
cd backend
DATABASE_URL="postgres://aiexphub:aiexphub@localhost:5432/aiexphub?sslmode=disable" go run ./cmd/server migrate
```

### 3. Start backend (dev mode)

```bash
cd backend
DEV_MODE=true \
DATABASE_URL="postgres://aiexphub:aiexphub@localhost:5432/aiexphub?sslmode=disable" \
CORS_ORIGINS="http://localhost:5173" \
SLACK_ENABLED=false \
EMAIL_ENABLED=false \
go run ./cmd/server
```

### 4. Start frontend

```bash
cd frontend
npm install
npm run dev
```

### 5. Open browser

Navigate to http://localhost:5173. In dev mode, you are automatically authenticated as an admin user.

## Testing V2 Features

### User Management

1. Navigate to the admin panel (gear icon in nav bar)
2. View the user list — in dev mode, you should see the "Dev Admin" user
3. Try changing a user's role
4. Navigate to any experiment and try reassigning ownership using the user picker

### Comments

1. Open any experiment detail page
2. Scroll to the activity feed section
3. Type a comment and submit
4. Verify it appears in the timeline
5. Try replying to a comment

### Notifications (requires Slack/email configuration)

To test Slack notifications locally:
```bash
SLACK_ENABLED=true \
SLACK_BOT_TOKEN="xoxb-your-test-token" \
SLACK_DEFAULT_CHANNEL="#test-channel" \
```

To test email notifications locally (using mailhog):
```bash
docker run -d -p 1025:1025 -p 8025:8025 mailhog/mailhog
EMAIL_ENABLED=true \
SMTP_HOST=localhost \
SMTP_PORT=1025 \
SMTP_FROM=hub@example.com \
```

Then trigger a status change on an experiment and check the configured channel/mailhog UI.

### MVP Definition

1. Open an experiment detail page
2. Find the "MVP Definition" section
3. Add feature items with priorities (must-have, should-have, nice-to-have)
4. Mark some as complete — observe the completion percentage update
5. Add an out-of-scope item
6. Check the portfolio view for the MVP completion indicator

### Business Analysis

1. Open an experiment detail page
2. Navigate to the "Business Analysis" tab/section
3. Fill in Market Analysis (TAM/SAM/SOM)
4. Fill in GTM Strategy
5. Fill in ROI Projection with costs and benefits
6. Add a competitor entry
7. Add a risk entry
8. Go to the portfolio view and try sorting by ROI or market size

## Running Tests

```bash
cd backend

# Run all tests
go test ./...

# Run service tests only
go test ./internal/service/...

# Run with verbose output
go test -v ./internal/service/...

# Run a specific test
go test -v -run TestExperimentStatusTransitions ./internal/service/...
```

## Docker Compose (full stack)

```bash
cd deploy/docker-compose
docker-compose build
docker-compose up -d

# Run migrations
docker-compose exec app /app/server migrate

# Access at http://localhost:8080
```

## New Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| SLACK_ENABLED | no | false | Enable Slack notifications |
| SLACK_BOT_TOKEN | if Slack enabled | | Slack bot OAuth token |
| SLACK_DEFAULT_CHANNEL | if Slack enabled | | Default notification channel |
| EMAIL_ENABLED | no | false | Enable email notifications |
| SMTP_HOST | if email enabled | | SMTP server host |
| SMTP_PORT | if email enabled | 587 | SMTP server port |
| SMTP_USERNAME | if email enabled | | SMTP auth username |
| SMTP_PASSWORD | if email enabled | | SMTP auth password |
| SMTP_FROM | if email enabled | | Sender email address |
| DIGEST_SCHEDULE | no | 0 9 * * 1 | Weekly digest cron (Monday 9am UTC) |
