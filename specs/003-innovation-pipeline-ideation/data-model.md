# Data Model: Innovation Pipeline & Ideation System

**Feature**: 003-innovation-pipeline-ideation
**Date**: 2026-03-15

## Entities

### ideas

Primary entity for innovation proposals.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | Unique identifier |
| title | TEXT | NOT NULL, CHECK(char_length <= 255) | Idea title |
| problem_description | TEXT | NOT NULL | Problem being solved |
| proposed_approach | TEXT | | Suggested solution approach |
| expected_impact | TEXT | | Anticipated business impact |
| category_id | UUID | FK → idea_categories(id) | Classification category |
| pipeline_stage | pipeline_stage ENUM | NOT NULL, DEFAULT 'p1_ideation' | Current pipeline stage |
| status | idea_status ENUM | NOT NULL, DEFAULT 'submitted' | Idea status |
| submitter_id | TEXT | NOT NULL | OIDC subject_id of creator |
| vote_count | INTEGER | NOT NULL, DEFAULT 0 | Denormalized vote count |
| experiment_id | UUID | FK → experiments(id), NULLABLE | Linked experiment (set on P1→P2) |
| is_leadership_sponsored | BOOLEAN | NOT NULL, DEFAULT FALSE | Fast-tracked by leadership |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Last update timestamp |
| archived_at | TIMESTAMPTZ | NULLABLE | Soft-delete timestamp |

**Indexes**:
- `ideas_category_idx` on `(category_id)`
- `ideas_pipeline_stage_idx` on `(pipeline_stage)`
- `ideas_status_idx` on `(status)`
- `ideas_submitter_idx` on `(submitter_id)`
- `ideas_vote_count_idx` on `(vote_count DESC)`
- `ideas_trgm_idx` GIN on `((title || ' ' || problem_description) gin_trgm_ops)` — for duplicate detection
- `ideas_created_at_idx` on `(created_at DESC)`

**Enums**:
- `pipeline_stage`: `p1_ideation`, `p2_hypothesis`, `p3_mvp`, `p4_productization`
- `idea_status`: `submitted`, `in_progress`, `archived`

### idea_votes

Records user upvotes on ideas.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | Unique identifier |
| idea_id | UUID | FK → ideas(id) ON DELETE CASCADE, NOT NULL | Voted idea |
| voter_id | TEXT | NOT NULL | OIDC subject_id of voter |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Vote timestamp |

**Constraints**:
- UNIQUE `(idea_id, voter_id)` — one vote per user per idea

**Indexes**:
- `idea_votes_idea_idx` on `(idea_id)`
- `idea_votes_voter_idx` on `(voter_id)`

### idea_stage_transitions

Audit trail of pipeline stage changes.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | Unique identifier |
| idea_id | UUID | FK → ideas(id) ON DELETE CASCADE, NOT NULL | Transitioned idea |
| from_stage | pipeline_stage ENUM | NOT NULL | Previous stage |
| to_stage | pipeline_stage ENUM | NOT NULL | New stage |
| rationale | TEXT | NOT NULL | Reason for transition |
| actor_id | TEXT | NOT NULL | OIDC subject_id of person making transition |
| actor_name | TEXT | NOT NULL | Display name of actor |
| is_fast_track | BOOLEAN | NOT NULL, DEFAULT FALSE | Was this a leadership fast-track |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Transition timestamp |

**Indexes**:
- `idea_stage_transitions_idea_idx` on `(idea_id, created_at DESC)`

### idea_categories

Configurable classification tags for ideas.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | Unique identifier |
| name | TEXT | NOT NULL, UNIQUE | Category name |
| display_order | INTEGER | NOT NULL, DEFAULT 0 | Sort order for display |
| is_active | BOOLEAN | NOT NULL, DEFAULT TRUE | Soft-delete flag |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Last update timestamp |

**Seed data** (FR-028):
1. cost_reduction — "Cost Reduction"
2. revenue_growth — "Revenue Growth"
3. customer_experience — "Customer Experience"
4. operational_efficiency — "Operational Efficiency"
5. compliance — "Compliance"
6. research — "Research"

### idea_comments

Discussion entries on ideas (follows existing Comment pattern from feature 002).

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | UUID | PK, DEFAULT gen_random_uuid() | Unique identifier |
| idea_id | UUID | FK → ideas(id) ON DELETE CASCADE, NOT NULL | Parent idea |
| author_id | TEXT | NOT NULL | OIDC subject_id of author |
| parent_id | UUID | FK → idea_comments(id), NULLABLE | Parent comment for threading |
| content | TEXT | NOT NULL, CHECK(char_length <= 5000) | Comment text |
| is_deleted | BOOLEAN | NOT NULL, DEFAULT FALSE | Soft-delete flag |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Creation timestamp |
| updated_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() | Last update timestamp |

**Indexes**:
- `idea_comments_idea_created_idx` on `(idea_id, created_at)`
- `idea_comments_parent_idx` on `(parent_id)`

## Relationships

```text
ideas ──────┬──── 1:N ──── idea_votes
            ├──── 1:N ──── idea_stage_transitions
            ├──── 1:N ──── idea_comments
            ├──── N:1 ──── idea_categories
            └──── 1:1 ──── experiments (nullable, via experiment_id FK)

idea_comments ──── 1:N ──── idea_comments (self-referential, one level threading)
```

## State Transitions

### Pipeline Stage Flow

```text
                    ┌─────────────────────────────────────┐
                    │         (regression allowed)         │
                    ▼                                      │
┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐
│    P1    │──▶│    P2    │──▶│    P3    │──▶│    P4    │
│ Ideation │   │Hypothesis│   │   MVP    │   │Productize│
└──────────┘   └──────────┘   └──────────┘   └──────────┘
     │              ▲              ▲              ▲
     │              │              │              │
     └──────────────┴──────────────┴──────────────┘
                  (fast-track: admin only)
```

- **Normal advancement**: Editor/Admin, sequential (P1→P2→P3→P4), requires rationale
- **Regression**: Editor/Admin, any stage back to any lower stage, requires rationale
- **Fast-track**: Admin only, P1 directly to P2/P3/P4, no vote requirement
- **P1→P2 special**: Creates linked experiment record automatically
- **Entry criteria**: Advisory only (displayed, not enforced)

### Idea Status Flow

```text
submitted ──▶ in_progress ──▶ archived
    │                            ▲
    └────────────────────────────┘
```

- `submitted`: Initial status on creation
- `in_progress`: Set when idea advances beyond P1
- `archived`: Soft-delete, hidden from default view, accessible via filter
