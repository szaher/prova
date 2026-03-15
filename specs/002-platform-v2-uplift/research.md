# Research: Platform V2 Uplift

**Feature**: 002-platform-v2-uplift
**Date**: 2026-03-14

## R1: Component Library Selection

**Decision**: Ant Design 5.x

**Rationale**: Ant Design provides a comprehensive, enterprise-grade React component library with built-in form controls, data tables, charts, layout primitives, and a powerful theming system via CSS-in-JS tokens. It is well-suited for internal tools and admin dashboards, which matches the hub's use case. Version 5.x uses a token-based theme system that supports full customization without CSS overrides.

**Alternatives Considered**:
- **shadcn/ui + Tailwind**: Highly customizable and lightweight, but requires building more components from scratch. Better for consumer-facing products where unique branding matters. The hub is an internal tool where speed of delivery matters more than visual uniqueness.
- **Chakra UI**: Good component coverage but smaller ecosystem than Ant Design. Theming is strong but the table component is basic compared to Ant Design's `Table` with built-in sorting, filtering, and pagination.
- **Mantine**: Modern and well-designed but smaller community. Good alternative if Ant Design's bundle size becomes a concern.
- **Material UI (MUI)**: Comprehensive but heavily opinionated toward Material Design. Less natural fit for enterprise/internal tools.

**Key Ant Design Components to Use**:
- `Layout`, `Menu`, `Breadcrumb` for app shell
- `Table` with built-in sort/filter/pagination for portfolio and data tables
- `Form`, `Input`, `Select`, `InputNumber`, `DatePicker` for all forms
- `Card`, `Statistic`, `Progress`, `Tag`, `Badge` for dashboard KPIs
- `Timeline` for activity feed
- `Collapse` for experiment detail sections
- `Modal`, `Drawer` for contextual dialogs
- `notification` (programmatic) for toast messages
- `Skeleton` for loading states
- `Tabs` for organizing business analysis sections

## R2: Slack Integration Pattern

**Decision**: Use the `slack-go/slack` Go library with the Slack Web API (chat.postMessage).

**Rationale**: The Slack Web API is the standard approach for bot-to-channel messaging. A workspace-level bot token (xoxb-*) allows posting to any channel the bot is invited to. The `slack-go/slack` library is the most popular Go Slack client with full API coverage.

**Alternatives Considered**:
- **Incoming Webhooks**: Simpler setup (one URL per channel) but less flexible — cannot dynamically select channels, no rich message formatting beyond basic blocks, and webhook URLs are per-channel, requiring reconfiguration when channels change.
- **Slack Events API**: Designed for receiving events from Slack, not sending. Not relevant for outbound notifications.

**Integration Architecture**:
- Admin configures: Slack bot token (stored as K8s secret, referenced by env var), default channel
- Per-experiment or per-team channel overrides (optional)
- Message format: Slack Block Kit for rich formatting (title, status badge, actor, link button)
- Delivery: Async via in-process worker goroutine with buffered channel queue
- Retry: 3 attempts with exponential backoff (1s, 5s, 25s)
- Failure logging: Notification delivery failures logged to application log with experiment ID

## R3: Email Delivery Pattern

**Decision**: Go standard library `net/smtp` with `html/template` for email body rendering. Configure via SMTP relay (e.g., organization's mail server or a transactional service like SendGrid/SES via SMTP interface).

**Rationale**: Using the standard SMTP interface keeps the implementation simple and avoids vendor lock-in. Most organizations provide an SMTP relay for internal applications. The `html/template` package provides safe HTML rendering for email bodies.

**Alternatives Considered**:
- **SendGrid/SES SDK**: Vendor-specific. If the organization uses one of these, SMTP interface still works without SDK dependency.
- **Mailgun API**: Same concern as above.
- **Go `gomail` library**: Adds a dependency for minor convenience. Standard library is sufficient.

**Email Types**:
1. **Event notifications**: Sent per-event (status change, decision, comment). Subject: "[AI Hub] {experiment_title}: {event_type}". Body: HTML template with event details and link.
2. **Weekly digest**: Sent on configured schedule (default: Monday 9am UTC). Subject: "[AI Hub] Weekly Experiment Portfolio Digest". Body: HTML summary with KPIs, recent decisions, stale warnings, new comments.
3. **Stale experiment reminders**: Triggered by staleness check (cron or on-demand). Subject: "[AI Hub] Experiment needs attention: {title}".

**Configuration**: SMTP host, port, username, password (env vars / K8s secrets), from address, reply-to address.

## R4: Async Notification Worker Design

**Decision**: In-process goroutine worker with buffered Go channel as queue.

**Rationale**: The hub is a low-to-medium traffic internal application (estimated <100 notifications/day). An in-process worker with a buffered channel is the simplest reliable approach. No external message broker (Redis, RabbitMQ, NATS) needed for this scale.

**Alternatives Considered**:
- **External message queue (Redis/NATS)**: Over-engineered for the expected volume. Adds operational complexity (another service to deploy and monitor). Can be added later if scale demands it.
- **Database-backed queue**: More durable than in-memory channel but adds query load. Reasonable upgrade path if notification volume grows or if at-least-once delivery becomes critical.
- **Cron-based batch**: Loses real-time delivery. Not suitable for event-driven notifications.

**Design**:
- Worker starts with the server, reads from a buffered channel (capacity: 1000)
- Event producers (handlers/services) push notification events to the channel (non-blocking; drop if full with warning log)
- Worker processes events sequentially, dispatching to Slack and/or email based on recipient preferences
- Retry logic: 3 attempts with exponential backoff per notification
- Shutdown: Worker drains remaining channel items on SIGTERM (with 10s timeout)

## R5: Business Analysis Data Model Strategy

**Decision**: Store each business analysis type (market analysis, GTM, ROI, competitive, risk) as a separate entity/table with a one-to-one or one-to-many relationship to experiments.

**Rationale**: Each analysis type has a distinct schema with different fields, validation rules, and query patterns. Separate tables allow clean data modeling, efficient queries for portfolio comparisons (e.g., "sort by TAM"), and independent evolution of each analysis type. Using JSONB columns for the entire business analysis would sacrifice queryability.

**Alternatives Considered**:
- **Single JSONB column on experiments**: Simple to implement but impossible to sort/filter at the database level. Would require loading all experiments into memory for portfolio comparisons.
- **EAV (Entity-Attribute-Value) pattern**: Maximum flexibility but terrible query performance and developer experience.
- **Single `business_analysis` table with type discriminator**: Leads to sparse rows with many NULL columns.

**Schema Approach**:
- `market_analyses`: One per experiment. Fields: tam_value, tam_currency, tam_source, tam_confidence, sam_value, sam_source, sam_confidence, som_value, som_source, som_confidence, assessed_at.
- `gtm_strategies`: One per experiment. Fields: target_audience, value_proposition, channels (text array), pricing_model, key_partnerships (text array), launch_timeline (date range), readiness_level (enum: draft/in_progress/ready).
- `roi_projections`: One per experiment. Fields: cost categories (JSONB array), benefit categories (JSONB array), payback_period_months, discount_rate, npv, projection_date.
- `competitive_entries`: Many per experiment. Fields: competitor_name, description, feature_scores (JSONB map).
- `risk_entries`: Many per experiment. Fields: category (enum), description, likelihood (1-5), impact (1-5), risk_score (computed), mitigation.

## R6: User Auto-Registration Strategy

**Decision**: Upsert user record in the auth middleware on every authenticated request, creating on first login and updating last_login on subsequent requests.

**Rationale**: The auth middleware already extracts user identity from the OIDC token. Adding an upsert at this point ensures every authenticated user has a persistent record without requiring a separate registration flow. This aligns with the Lightweight by Default principle.

**Alternatives Considered**:
- **Separate registration endpoint**: Adds friction. Users would need to explicitly register after OIDC login.
- **Background sync from IdP**: Requires IdP API access and SCIM integration. Over-engineered for the MVP.
- **Lazy creation only when needed**: Simpler but means the admin user list may be incomplete until users perform write actions.

**Implementation**:
- Auth middleware extracts: subject_id, display_name, email from OIDC claims
- Calls `userStore.Upsert(ctx, subjectID, displayName, email)` which:
  - INSERT if not exists (with default role = viewer)
  - UPDATE display_name, email, last_login_at if exists
  - Return the full user record (including role from DB, not token)
- User record from DB (with persisted role) is placed in request context
- DevAuthMiddleware updated to also upsert into user store

## R7: Testing Strategy

**Decision**: Go table-driven unit tests with testify for core service layer. Test against a real PostgreSQL database using docker-compose test profile or testcontainers.

**Rationale**: The most critical bugs in the MVP were at the service layer (state machine transitions, scoring calculations, nil pointer on admin handler). Unit tests for these services catch regressions. Integration tests against real PostgreSQL catch SQL bugs that mocks would miss.

**Test Scope for V2**:
1. **Service tests** (highest priority):
   - `experiment_service_test.go`: Status state machine transitions (valid, invalid, reopen with rationale)
   - `scoring_service_test.go`: Composite score calculation, weight updates, bulk recomputation
   - `duplicate_service_test.go`: Similarity threshold, edge cases
   - `user_service_test.go`: Upsert, role update, search, deactivation
   - `comment_service_test.go`: Create, reply, list with pagination
   - `notification_service_test.go`: Preference matching, event routing
2. **Store tests** (medium priority):
   - User store CRUD
   - Comment store with threading
3. **Handler tests** (lower priority, deferred if needed):
   - Admin endpoints with real user store
   - Comment API contract tests

**Not in scope**: Frontend tests (deferred to a future feature), E2E tests.
