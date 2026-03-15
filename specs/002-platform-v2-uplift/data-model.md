# Data Model: Platform V2 Uplift

**Feature**: 002-platform-v2-uplift
**Date**: 2026-03-14
**Extends**: 001-experiment-hub-mvp data model

## New Entities

### User (migration 002)

Persistent record of an authenticated individual. Replaces the transient context-only user from MVP.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| subject_id | TEXT | UNIQUE, NOT NULL | OIDC subject identifier |
| display_name | TEXT | NOT NULL | From OIDC claims |
| email | TEXT | NOT NULL | From OIDC claims |
| role | TEXT | NOT NULL, default 'viewer' | admin, editor, viewer |
| is_active | BOOLEAN | NOT NULL, default true | Soft deactivation |
| last_login_at | TIMESTAMPTZ | | Updated on each authentication |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: subject_id (unique), email, display_name (for search)

**Relationships**:
- Referenced by: experiments.owner_id, comments.author_id, decisions.reviewer_id, notification_preferences.user_id
- Note: The existing `experiments` table references owner by `owner_id` (text, OIDC subject_id). This remains a text foreign key to `users.subject_id` for backward compatibility.

### Comment (migration 003)

Free-text entry attached to an experiment for collaboration.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id, NOT NULL | |
| author_id | TEXT | FK → users.subject_id, NOT NULL | |
| parent_id | UUID | FK → comments.id, NULL | For flat threading (one level) |
| content | TEXT | NOT NULL, max 5000 chars | |
| is_deleted | BOOLEAN | NOT NULL, default false | Soft delete with audit |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id + created_at (composite, for feed queries), parent_id
**Validation**: content length <= 5000 characters, enforced at API and DB level

### Notification Preference (migration 004)

Per-user notification configuration.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| user_id | TEXT | FK → users.subject_id, NOT NULL | |
| channel | TEXT | NOT NULL | 'slack', 'email', 'digest' |
| event_type | TEXT | NOT NULL | 'status_change', 'decision', 'comment', 'metric_update', 'ownership_change', 'stale_warning' |
| enabled | BOOLEAN | NOT NULL, default true | |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: user_id + channel + event_type (unique composite)

### Notification Log (migration 004)

Record of sent notifications for debugging and retry tracking.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id | |
| recipient_id | TEXT | FK → users.subject_id | |
| channel | TEXT | NOT NULL | 'slack', 'email' |
| event_type | TEXT | NOT NULL | |
| status | TEXT | NOT NULL | 'pending', 'sent', 'failed', 'retrying' |
| attempts | INTEGER | NOT NULL, default 0 | |
| last_error | TEXT | | Last failure message |
| sent_at | TIMESTAMPTZ | | |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id, recipient_id, status + created_at (for retry queries)

### MVP Feature Item (migration 005)

A scoped deliverable within an experiment's MVP definition.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id, NOT NULL | |
| name | TEXT | NOT NULL | |
| description | TEXT | | |
| priority | TEXT | NOT NULL | 'must_have', 'should_have', 'nice_to_have' |
| acceptance_criteria | TEXT | | |
| is_completed | BOOLEAN | NOT NULL, default false | |
| is_in_scope | BOOLEAN | NOT NULL, default true | false = out-of-scope item |
| sort_order | INTEGER | NOT NULL, default 0 | For user-defined ordering |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id + sort_order (composite)

### Market Analysis (migration 006)

TAM/SAM/SOM market sizing data. One per experiment.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id, UNIQUE, NOT NULL | One-to-one |
| tam_value | NUMERIC(15,2) | | Total Addressable Market |
| tam_source | TEXT | | Data source citation |
| tam_confidence | TEXT | | 'high', 'medium', 'low' |
| sam_value | NUMERIC(15,2) | | Serviceable Addressable Market |
| sam_source | TEXT | | |
| sam_confidence | TEXT | | |
| som_value | NUMERIC(15,2) | | Serviceable Obtainable Market |
| som_source | TEXT | | |
| som_confidence | TEXT | | |
| currency | TEXT | NOT NULL, default 'USD' | |
| assessed_at | DATE | | Date of assessment |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id (unique)

### GTM Strategy (migration 006)

Go-to-market strategy canvas. One per experiment.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id, UNIQUE, NOT NULL | One-to-one |
| target_audience | TEXT | | Max 20000 chars |
| value_proposition | TEXT | | Max 20000 chars |
| channels | TEXT[] | | Array of distribution channels |
| pricing_model | TEXT | | Max 20000 chars |
| key_partnerships | TEXT[] | | Array of partner names |
| launch_timeline_start | DATE | | |
| launch_timeline_end | DATE | | |
| readiness_level | TEXT | NOT NULL, default 'draft' | 'draft', 'in_progress', 'ready' |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id (unique)

### ROI Projection (migration 006)

Financial projection data. One per experiment.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id, UNIQUE, NOT NULL | One-to-one |
| costs | JSONB | NOT NULL, default '[]' | Array of {category, description, amount} |
| benefits | JSONB | NOT NULL, default '[]' | Array of {category, description, amount} |
| payback_period_months | INTEGER | | |
| discount_rate | NUMERIC(5,4) | | e.g., 0.1000 for 10% |
| npv | NUMERIC(15,2) | | Computed or entered |
| currency | TEXT | NOT NULL, default 'USD' | |
| projection_date | DATE | | |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id (unique), npv (for portfolio sorting)

### Competitive Entry (migration 006)

Competitor record. Many per experiment.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id, NOT NULL | |
| competitor_name | TEXT | NOT NULL | |
| description | TEXT | | |
| feature_scores | JSONB | NOT NULL, default '{}' | Map of dimension → score (1-5) |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id

### Risk Entry (migration 006)

Risk assessment record. Many per experiment.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, default gen_random_uuid() | |
| experiment_id | UUID | FK → experiments.id, NOT NULL | |
| category | TEXT | NOT NULL | 'technical', 'market', 'regulatory', 'operational' |
| description | TEXT | NOT NULL | |
| likelihood | INTEGER | NOT NULL, CHECK 1-5 | |
| impact | INTEGER | NOT NULL, CHECK 1-5 | |
| risk_score | INTEGER | NOT NULL, generated as likelihood * impact | |
| mitigation | TEXT | | |
| created_at | TIMESTAMPTZ | NOT NULL, default now() | |
| updated_at | TIMESTAMPTZ | NOT NULL, default now() | |

**Indexes**: experiment_id, risk_score (for sorting)

## Modified Entities

### Experiment (existing)

No schema changes. The `owner_id` field (TEXT) now references `users.subject_id` via application-level foreign key. The portfolio query is extended to JOIN with new business analysis tables for sorting/filtering.

### History Entry (existing)

New `entry_type` values added:
- `comment` — when a comment is posted
- `comment_reply` — when a reply is posted
- `mvp_item_added` — when an MVP feature item is created
- `mvp_item_completed` — when an MVP item is marked complete
- `business_analysis_updated` — when any business analysis section is saved

## System Configuration

### Slack Configuration (environment variables, not DB)

| Variable | Description |
|----------|-------------|
| SLACK_BOT_TOKEN | Slack bot OAuth token (xoxb-*) |
| SLACK_DEFAULT_CHANNEL | Default channel for notifications |
| SLACK_ENABLED | Enable/disable Slack notifications (true/false) |

### Email Configuration (environment variables, not DB)

| Variable | Description |
|----------|-------------|
| SMTP_HOST | SMTP server hostname |
| SMTP_PORT | SMTP server port (default: 587) |
| SMTP_USERNAME | SMTP authentication username |
| SMTP_PASSWORD | SMTP authentication password |
| SMTP_FROM | Sender email address |
| EMAIL_ENABLED | Enable/disable email notifications (true/false) |
| DIGEST_SCHEDULE | Weekly digest cron expression (default: "0 9 * * 1" = Monday 9am) |

### Admin Configuration (DB, managed via admin API)

| Setting | Description | Default |
|---------|-------------|---------|
| base_currency | Currency for portfolio financial comparisons | USD |
| stale_threshold_days | Days without update before experiment is flagged stale | 30 |
