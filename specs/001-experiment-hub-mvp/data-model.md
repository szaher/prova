# Data Model: AI Experiment Hub MVP

**Date**: 2026-03-13
**Feature**: 001-experiment-hub-mvp

## Entity Relationship Overview

```text
User (external IdP)
 ├── owns ──────────> Experiment (1:N)
 └── reviews ───────> Decision (1:N)

Experiment
 ├── has ───────────> Hypothesis (1:1)
 ├── has ───────────> Metric (1:N)
 ├── has ───────────> SpendRecord (1:N)
 ├── has ───────────> Artifact (1:N)
 ├── has ───────────> Decision (1:N)
 ├── has ───────────> Score (1:1)
 ├── has ───────────> WebhookMapping (1:N)
 └── has ───────────> HistoryEntry (1:N)
```

## Entities

### Experiment

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK, auto-generated | FR-003 |
| title | text | NOT NULL, max 255 | FR-002 |
| problem_statement | text | NOT NULL | FR-002 |
| team | text | NOT NULL | For filtering (FR-013) |
| owner_id | text | NOT NULL, references IdP subject | FR-005, exactly one owner |
| owner_name | text | NOT NULL | Display name cached from IdP |
| status | enum | NOT NULL, default 'proposed' | proposed, active, paused, under_review, closed |
| review_state | enum | NOT NULL, default 'draft' | draft, ready_for_review, reviewed |
| intended_review_date | date | NOT NULL, default created_at + 30 days | Constitution P1, FR-002 |
| created_at | timestamptz | NOT NULL, auto | FR-006 |
| updated_at | timestamptz | NOT NULL, auto | FR-019 stale detection |
| closed_at | timestamptz | nullable | Set on closure |

**Valid status transitions** (FR-004):
- proposed > active
- active > under_review
- active > paused
- under_review > closed
- under_review > paused
- paused > active (resumes to active)
- paused > under_review (resumes to under_review)
- closed > proposed (requires reopen_rationale in HistoryEntry)

**Uniqueness**: `id` is globally unique. Duplicate detection uses `pg_trgm` similarity on `title` + `problem_statement` (FR-015).

### Hypothesis

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment, UNIQUE | 1:1 relationship |
| statement | text | NOT NULL | Falsifiable hypothesis (FR-007) |
| success_criteria | text | NOT NULL | FR-007 |
| failure_criteria | text | NOT NULL | FR-007 |
| created_at | timestamptz | NOT NULL | |
| updated_at | timestamptz | NOT NULL | |

### Metric

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment | 1:N |
| name | text | NOT NULL | Human-readable metric name |
| unit | text | NOT NULL | e.g., "percentage", "seconds", "USD" |
| baseline_value | numeric | nullable | FR-008, required before review-ready |
| target_value | numeric | nullable | FR-008, required before review-ready |
| current_value | numeric | nullable | Updated over time |
| measurement_description | text | nullable | How this metric is measured |
| created_at | timestamptz | NOT NULL | |
| updated_at | timestamptz | NOT NULL | |

**Validation**: At least one Metric with non-null `baseline_value` and `target_value` required before experiment can transition to `ready_for_review` (FR-002).

### SpendRecord

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment | 1:N |
| amount | numeric(12,2) | NOT NULL | FR-009 |
| currency | text | NOT NULL, default 'USD' | |
| description | text | nullable | What the spend covers |
| recorded_date | date | NOT NULL | When spend occurred |
| recorded_by | text | NOT NULL | IdP subject |
| created_at | timestamptz | NOT NULL | |

### Artifact

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment | 1:N |
| title | text | NOT NULL | Display name |
| artifact_type | enum | NOT NULL | document, demo, repository, dashboard, report |
| url | text | NOT NULL | Reference link, no payload storage (FR-010, FR-023) |
| added_by | text | NOT NULL | IdP subject |
| created_at | timestamptz | NOT NULL | |

### Decision

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment | 1:N (decision history, FR-018) |
| decision_type | enum | NOT NULL | stop, continue, standardize, productize (FR-016) |
| rationale | text | NOT NULL | FR-017, cannot be empty |
| reviewer_id | text | NOT NULL | IdP subject |
| reviewer_name | text | NOT NULL | Display name |
| created_at | timestamptz | NOT NULL | |

### Score

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment, UNIQUE | 1:1 |
| impact | smallint | NOT NULL, CHECK 1-5 | FR-011 |
| feasibility | smallint | NOT NULL, CHECK 1-5 | FR-011 |
| evidence_strength | smallint | NOT NULL, CHECK 1-5 | FR-011 |
| strategic_alignment | smallint | NOT NULL, CHECK 1-5 | FR-011 |
| cost_efficiency | smallint | NOT NULL, CHECK 1-5 | FR-011 |
| composite_score | numeric(4,2) | NOT NULL, computed | Weighted average |
| scored_by | text | NOT NULL | IdP subject |
| created_at | timestamptz | NOT NULL | |
| updated_at | timestamptz | NOT NULL | |

### ScoreWeight (Admin-configurable)

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| dimension | enum | NOT NULL, UNIQUE | impact, feasibility, evidence_strength, strategic_alignment, cost_efficiency |
| weight | numeric(3,2) | NOT NULL, CHECK > 0 | Default 1.0 for all |
| updated_by | text | NOT NULL | Admin IdP subject |
| updated_at | timestamptz | NOT NULL | |

**Composite score formula**: `SUM(dimension_score * dimension_weight) / SUM(dimension_weight)`

### WebhookMapping

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment | 1:N |
| source_type | enum | NOT NULL | github, jira (FR-026) |
| source_identifier | text | NOT NULL | e.g., "org/repo" or "PROJECT-KEY" |
| field_mappings | jsonb | NOT NULL | Maps source events to experiment fields (FR-027) |
| secret_ref | text | NOT NULL | K8s secret name for HMAC verification |
| created_by | text | NOT NULL | Editor or Admin IdP subject |
| is_active | boolean | NOT NULL, default true | |
| created_at | timestamptz | NOT NULL | |
| updated_at | timestamptz | NOT NULL | |

### HistoryEntry

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| experiment_id | UUID | FK > Experiment | 1:N |
| entry_type | enum | NOT NULL | status_change, owner_change, decision, metric_update, spend_added, artifact_added, webhook_update, reopen |
| previous_value | jsonb | nullable | Snapshot of changed field(s) before |
| new_value | jsonb | NOT NULL | Snapshot of changed field(s) after |
| changed_by | text | NOT NULL | IdP subject or "webhook:<source>" |
| rationale | text | nullable | Required for reopen (FR-004) |
| created_at | timestamptz | NOT NULL | FR-006 |

### UserRole

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| subject_id | text | NOT NULL, UNIQUE | IdP subject identifier |
| display_name | text | NOT NULL | |
| role | enum | NOT NULL, default 'viewer' | admin, editor, viewer (FR-022) |
| created_at | timestamptz | NOT NULL | |
| updated_at | timestamptz | NOT NULL | |

**Role hierarchy**: admin > editor > viewer. Permission checks use `role >= required_role`.

## Indexes

- `experiments_owner_id_idx` on Experiment(owner_id) - ownership queries
- `experiments_status_idx` on Experiment(status) - portfolio filtering
- `experiments_team_idx` on Experiment(team) - portfolio filtering
- `experiments_updated_at_idx` on Experiment(updated_at) - stale detection
- `experiments_trgm_idx` GIN index on Experiment(title, problem_statement) using pg_trgm - duplicate detection
- `metrics_experiment_id_idx` on Metric(experiment_id)
- `spend_experiment_id_idx` on SpendRecord(experiment_id)
- `decisions_experiment_id_idx` on Decision(experiment_id)
- `history_experiment_id_idx` on HistoryEntry(experiment_id)
- `webhook_mappings_source_idx` on WebhookMapping(source_type, source_identifier) - webhook routing

## Completeness Check (Constitution Alignment)

| Constitution Requirement | Data Model Support |
|--------------------------|-------------------|
| Required minimum metadata (P1) | Experiment table enforces title, problem_statement, team, owner, status. Hypothesis, Metric tables enforce hypothesis + baselines. |
| Audit history (P3) | HistoryEntry captures all changes with actor and timestamp. |
| Spend tracking (P2) | SpendRecord with amount, currency, date, description. |
| Artifact links without payloads (P5) | Artifact stores URL reference only, no content. |
| Decision with rationale (P2) | Decision requires non-empty rationale. |
| RBAC (P5) | UserRole with three-tier hierarchy. |
| Stale detection (P4) | Experiment.updated_at + index enables 30-day threshold queries. |
| Dashboard KPIs (P2) | All KPIs computable from Experiment, Metric, SpendRecord, Decision tables via aggregate queries. |
