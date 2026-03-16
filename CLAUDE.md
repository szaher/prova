# aiexphub Development Guidelines

Auto-generated from all feature plans. Last updated: 2026-03-13

## Active Technologies
- Go 1.22+ (backend API), TypeScript 5.x (frontend) + Go chi router, pgx (PostgreSQL driver), golang-migrate, React 18, Vite, TanStack Query, Ant Design 5.x (component library), slack-go (Slack API), Go net/smtp + html/template (email) (002-platform-v2-uplift)
- PostgreSQL 16 (002-platform-v2-uplift)
- PostgreSQL 16 (pg_trgm extension already enabled for duplicate detection) (003-innovation-pipeline-ideation)
- Go 1.22+ (backend), TypeScript 5.x (frontend) + Go chi router, pgx (PostgreSQL driver), golang-migrate; React 18, Vite, TanStack Query, Ant Design 5.x (004-timeline-views)
- PostgreSQL 16 (existing) — new `activity_events` table + migration backfill (004-timeline-views)

- Go 1.22+ (backend API), TypeScript 5.x (frontend) + Go chi router, pgx (PostgreSQL driver), golang-migrate (schema migrations), React 18, Vite, TanStack Query (001-experiment-hub-mvp)

## Project Structure

```text
src/
tests/
```

## Commands

npm test && npm run lint

## Code Style

Go 1.22+ (backend API), TypeScript 5.x (frontend): Follow standard conventions

## Recent Changes
- 004-timeline-views: Added Go 1.22+ (backend), TypeScript 5.x (frontend) + Go chi router, pgx (PostgreSQL driver), golang-migrate; React 18, Vite, TanStack Query, Ant Design 5.x
- 003-innovation-pipeline-ideation: Added Go 1.22+ (backend API), TypeScript 5.x (frontend) + Go chi router, pgx (PostgreSQL driver), golang-migrate, React 18, Vite, TanStack Query, Ant Design 5.x
- 002-platform-v2-uplift: Added Go 1.22+ (backend API), TypeScript 5.x (frontend) + Go chi router, pgx (PostgreSQL driver), golang-migrate, React 18, Vite, TanStack Query, Ant Design 5.x (component library), slack-go (Slack API), Go net/smtp + html/template (email)


<!-- MANUAL ADDITIONS START -->
<!-- MANUAL ADDITIONS END -->
