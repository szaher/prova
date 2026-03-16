# Data Model: Portfolio Timeline Views

## New Entity: ActivityEvent

Persisted record of a portfolio action, written to `activity_events` table when mutations occur.

### Fields

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| id | UUID | PK, auto-generated | Unique event identifier |
| event_type | TEXT | NOT NULL | One of: `experiment_created`, `status_changed`, `decision_recorded`, `spend_added`, `artifact_added`, `owner_changed`, `idea_submitted`, `idea_stage_transition`, `idea_vote_milestone`, `metric_updated` |
| entity_type | TEXT | NOT NULL | `experiment` or `idea` |
| entity_id | UUID | NOT NULL | References experiment or idea ID |
| entity_title | TEXT | NOT NULL | Denormalized title for display without JOIN |
| actor_id | TEXT | NOT NULL | User subject_id who performed the action |
| actor_name | TEXT | NOT NULL | Denormalized display name for the actor |
| summary | TEXT | NOT NULL | Human-readable description (e.g., "Changed status from proposed to active") |
| metadata | JSONB | DEFAULT '{}' | Optional structured data (e.g., previous/new values, decision outcome) |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | When the event occurred |

### Indexes

| Index | Columns | Purpose |
|-------|---------|---------|
| activity_events_created_at_idx | created_at DESC | Feed ordering and time-range filtering |
| activity_events_entity_idx | entity_type, entity_id | Per-entity event lookup |
| activity_events_event_type_idx | event_type | Event type filtering |

### Relationships

- `entity_id` references either `experiments.id` or `ideas.id` (polymorphic, no FK constraint — entity_type disambiguates)
- `actor_id` references `users.subject_id` (no FK constraint — denormalized actor_name avoids JOIN)

### Notes

- No FK constraints on entity_id or actor_id — this is an append-only audit log. Denormalized fields (entity_title, actor_name) ensure the feed remains readable even if the source entity is later archived or the user renamed.
- The metadata JSONB column stores event-specific context without schema rigidity (e.g., for status_changed: `{"from": "proposed", "to": "active"}`; for decision_recorded: `{"outcome": "continue"}`).

## Derived Views (Not Persisted)

### LifecycleSegment

Computed from `history_entries` table for the Experiment Lifecycle Timeline.

| Field | Type | Description |
|-------|------|-------------|
| experiment_id | UUID | Experiment reference |
| experiment_title | TEXT | From experiments table |
| owner_name | TEXT | From experiments table |
| team | TEXT | From experiments table |
| status | TEXT | Experiment status during this segment |
| started_at | TIMESTAMPTZ | When this status began |
| ended_at | TIMESTAMPTZ | When this status ended (NULL if current) |
| decision_outcome | TEXT | If status is "decided", the decision value |

Derived by querying `history_entries` WHERE `entry_type = 'status_change'`, ordered by `created_at`, and computing intervals between successive entries. The first segment starts at `experiments.created_at`.

### StageDwell

Computed from `idea_stage_transitions` table for the Pipeline Progression Timeline.

| Field | Type | Description |
|-------|------|-------------|
| idea_id | UUID | Idea reference |
| idea_title | TEXT | From ideas table |
| stage | pipeline_stage | Pipeline stage (p1_ideation, p2_hypothesis, p3_mvp, p4_productization) |
| entered_at | TIMESTAMPTZ | When the idea entered this stage |
| exited_at | TIMESTAMPTZ | When the idea left this stage (NULL if current) |
| dwell_days | INTEGER | Computed duration in days |
| is_stalled | BOOLEAN | TRUE if dwell_days > 30 and exited_at is NULL |

Derived by querying `idea_stage_transitions` ordered by `created_at`. The first stage starts at `ideas.created_at` with `ideas.pipeline_stage` (or the first recorded `from_stage`).

## Existing Tables Used (Read-Only)

- **history_entries**: Source for lifecycle segments (status changes per experiment)
- **experiments**: Metadata for lifecycle bars (title, owner, team, status, created_at)
- **idea_stage_transitions**: Source for stage dwells (from_stage, to_stage, created_at)
- **ideas**: Metadata for pipeline tracks (title, pipeline_stage, created_at, category_id)
- **idea_categories**: Category names for pipeline filtering
- **decisions**: Backfill source for decision events
- **spend_records**: Backfill source for spend events
- **artifacts**: Backfill source for artifact events
