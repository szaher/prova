# Research: AI Experiment Hub MVP

**Date**: 2026-03-13
**Feature**: 001-experiment-hub-mvp

## R1: Backend Language and Framework

**Decision**: Go 1.22+ with chi router

**Rationale**: The repository lives in a Go workspace (`go/src/`), indicating organizational Go expertise. Go provides excellent performance for API services, strong concurrency for webhook processing, straightforward deployment as a single binary, and first-class OpenShift/Kubernetes tooling. The chi router is lightweight, idiomatic, and compatible with Go's standard `net/http` interfaces.

**Alternatives considered**:
- Python/FastAPI: Faster prototyping but weaker performance profile for concurrent webhook handling. Not aligned with existing repo structure.
- Node.js/Express: Good full-stack story with TypeScript frontend, but adds runtime dependency and less suited for the containerized Go ecosystem already in use.
- Backstage plugin: The original description mentioned Backstage, but building as a standalone service provides more flexibility, avoids Backstage's plugin lifecycle coupling, and allows the team to integrate with Backstage later via API if needed.

## R2: Storage Engine

**Decision**: PostgreSQL 16

**Rationale**: Relational model fits the structured domain (experiments, metrics, decisions with foreign key relationships). PostgreSQL provides strong JSONB support for flexible metadata fields, full-text search for duplicate detection, audit trail via triggers or application-level history tables, and mature Go drivers (pgx). Widely available on OpenShift via operators or managed services.

**Alternatives considered**:
- YAML-in-Git: Constitution allows this, but it creates merge conflicts at scale, lacks query/filter capabilities needed for the portfolio view, and makes webhook-driven updates difficult.
- SQLite: Simpler deployment but does not support concurrent writes from multiple pods or webhook handlers.
- MongoDB: Flexible schema but adds operational complexity without clear benefit given the well-defined domain model.

## R3: Frontend Framework

**Decision**: React 18 with TypeScript, Vite bundler, TanStack Query for server state

**Rationale**: React provides a mature component ecosystem for building the portfolio table, filtering, and form views. TypeScript ensures type safety across the API contract. Vite provides fast development builds. TanStack Query handles server state caching, refetching, and optimistic updates cleanly.

**Alternatives considered**:
- Server-rendered Go templates (htmx): Simpler stack but harder to build the interactive portfolio table with filtering, sorting, and real-time KPI updates.
- Vue/Nuxt: Comparable capability but React has broader enterprise adoption and hiring pool.
- Backstage UI: Would couple the frontend to Backstage's plugin system; deferred as a potential post-MVP integration.

## R4: Duplicate Detection Strategy

**Decision**: PostgreSQL full-text search with trigram similarity (`pg_trgm`) on title and problem statement fields

**Rationale**: At 200 experiments, a database-level similarity search is sufficient. `pg_trgm` provides fuzzy matching with configurable similarity thresholds, requires no external service, and can be indexed for performance. Title and problem statement are the primary duplicate indicators per the spec.

**Alternatives considered**:
- Exact title match: Too strict; misses near-duplicates with rephrased titles.
- Embedding-based similarity (vector search): Over-engineered for 200 experiments; adds ML infrastructure dependency.
- Elasticsearch: Adds operational complexity without proportional benefit at this scale.

## R5: Authentication and Authorization

**Decision**: OIDC integration with the organization's existing identity provider. JWT-based session tokens. Role mapping via JWT claims or a lightweight roles table.

**Rationale**: The spec assumes authentication is provided by the organization's IdP (FR assumption). OIDC is the standard protocol for enterprise SSO. Three roles (Admin, Editor, Viewer) are mapped from IdP groups or stored in a local roles table with IdP subject as the key. This avoids managing credentials while preserving RBAC.

**Alternatives considered**:
- API key authentication: Simpler but lacks user identity for ownership assignment and audit trails.
- Custom username/password: Violates the assumption that the organization's IdP handles auth.

## R6: Webhook Integration Architecture

**Decision**: Dedicated webhook endpoint per source (GitHub, Jira) with HMAC signature verification, async processing via a small in-process worker queue, and configurable field mappings stored in PostgreSQL.

**Rationale**: Separate endpoints simplify payload parsing (GitHub and Jira have very different webhook formats). HMAC verification ensures payload authenticity. In-process queue avoids the operational overhead of a message broker at MVP scale (100 concurrent users). Field mappings stored in the database allow Editors/Admins to configure integrations without code changes.

**Alternatives considered**:
- External message queue (RabbitMQ, Kafka): Over-engineered for MVP scale; adds infrastructure dependency.
- Synchronous processing: Simpler but risks timeout issues with slow database writes or validation logic.
- Generic webhook with transformer: Too abstract for MVP; GitHub and Jira have well-known schemas.

## R7: Deployment and GitOps

**Decision**: Multi-stage Containerfile producing a single Go binary + static frontend assets. Kustomize for environment overlays. Argo CD Application manifest for GitOps deployment to OpenShift.

**Rationale**: Single container simplifies deployment. Kustomize is native to OpenShift and avoids Helm template complexity. Argo CD is already in the org's ecosystem per the original description.

**Alternatives considered**:
- Separate backend/frontend containers with nginx: More operationally flexible but adds complexity for MVP.
- Helm charts: More powerful templating but heavier than needed for a single internal service.

## R8: Monthly Review Export Format

**Decision**: Server-generated HTML summary page with print-friendly CSS, plus a JSON API endpoint for programmatic consumption.

**Rationale**: Leadership reviewers need a "one-page summary" (SC-002). An HTML page with print CSS provides a shareable, browser-viewable format without external dependencies. The JSON endpoint enables future integrations (email reports, Slack summaries) without changing the core export logic.

**Alternatives considered**:
- PDF generation: Adds a library dependency (wkhtmltopdf or similar) and complicates container builds.
- CSV/spreadsheet export: Does not meet the "one-page visual summary" requirement.
- Markdown export: Good for Git-based review but not suitable for leadership consumption.
