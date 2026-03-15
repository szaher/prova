# API Contract: Ideas

**Base path**: `/api/v1/ideas`

## Endpoints

### POST /api/v1/ideas

Create a new idea.

**Auth**: Any authenticated user (RequireViewer)

**Request**:
```json
{
  "title": "string (required, max 255 chars)",
  "problem_description": "string (required)",
  "proposed_approach": "string (optional)",
  "expected_impact": "string (optional)",
  "category_id": "uuid (required)"
}
```

**Response** `201 Created`:
```json
{
  "id": "uuid",
  "title": "string",
  "problem_description": "string",
  "proposed_approach": "string",
  "expected_impact": "string",
  "category_id": "uuid",
  "category_name": "string",
  "pipeline_stage": "p1_ideation",
  "status": "submitted",
  "submitter_id": "string",
  "submitter_name": "string",
  "vote_count": 0,
  "experiment_id": null,
  "is_leadership_sponsored": false,
  "has_voted": false,
  "created_at": "ISO 8601",
  "updated_at": "ISO 8601"
}
```

**Errors**: `400` invalid/missing fields, `401` unauthenticated

---

### GET /api/v1/ideas

List ideas with filtering, sorting, and pagination.

**Auth**: Any authenticated user (RequireViewer)

**Query params**:
| Param | Type | Default | Description |
|-------|------|---------|-------------|
| category_id | uuid | | Filter by category |
| pipeline_stage | string | | Filter by stage (p1_ideation, p2_hypothesis, etc.) |
| status | string | | Filter by status (submitted, in_progress, archived) |
| sort | string | created_at | Sort field: vote_count, created_at, updated_at |
| order | string | desc | Sort order: asc, desc |
| page | int | 1 | Page number |
| per_page | int | 20 | Items per page (max 100) |

**Response** `200 OK`:
```json
{
  "ideas": [
    {
      "id": "uuid",
      "title": "string",
      "problem_description": "string (truncated to 200 chars)",
      "category_id": "uuid",
      "category_name": "string",
      "pipeline_stage": "p1_ideation",
      "status": "submitted",
      "submitter_id": "string",
      "submitter_name": "string",
      "vote_count": 12,
      "experiment_id": null,
      "is_leadership_sponsored": false,
      "has_voted": true,
      "comment_count": 5,
      "created_at": "ISO 8601",
      "updated_at": "ISO 8601"
    }
  ],
  "total": 45,
  "page": 1,
  "per_page": 20
}
```

**Notes**: Default status filter excludes `archived` unless explicitly requested. `has_voted` is relative to the requesting user.

---

### GET /api/v1/ideas/{ideaID}

Get full idea detail.

**Auth**: Any authenticated user (RequireViewer)

**Response** `200 OK`:
```json
{
  "id": "uuid",
  "title": "string",
  "problem_description": "string",
  "proposed_approach": "string",
  "expected_impact": "string",
  "category_id": "uuid",
  "category_name": "string",
  "pipeline_stage": "p1_ideation",
  "pipeline_stage_display": "P1 — Ideation",
  "status": "submitted",
  "submitter_id": "string",
  "submitter_name": "string",
  "vote_count": 12,
  "has_voted": true,
  "experiment_id": "uuid or null",
  "is_leadership_sponsored": false,
  "stage_history": [
    {
      "id": "uuid",
      "from_stage": "p1_ideation",
      "to_stage": "p2_hypothesis",
      "rationale": "Strong community support, clear problem statement",
      "actor_name": "Jane Doe",
      "is_fast_track": false,
      "created_at": "ISO 8601"
    }
  ],
  "created_at": "ISO 8601",
  "updated_at": "ISO 8601"
}
```

**Errors**: `404` idea not found

---

### PATCH /api/v1/ideas/{ideaID}

Edit an idea (only in P1 stage, by submitter/editor/admin).

**Auth**: Submitter, Editor, or Admin (RequireViewer + service-level check)

**Request**:
```json
{
  "title": "string (optional, max 255 chars)",
  "problem_description": "string (optional)",
  "proposed_approach": "string (optional)",
  "expected_impact": "string (optional)",
  "category_id": "uuid (optional)"
}
```

**Response** `200 OK`: Full idea object (same as GET detail)

**Errors**: `400` validation, `403` not authorized or idea not in P1, `404` not found

---

### POST /api/v1/ideas/{ideaID}/archive

Archive an idea (soft-delete).

**Auth**: Submitter, Editor, or Admin

**Response** `200 OK`:
```json
{
  "id": "uuid",
  "status": "archived",
  "archived_at": "ISO 8601"
}
```

**Errors**: `403` not authorized, `404` not found

---

### POST /api/v1/ideas/check-duplicates

Check for similar existing ideas before submission.

**Auth**: Any authenticated user (RequireViewer)

**Request**:
```json
{
  "title": "string (required)",
  "problem_description": "string (required)"
}
```

**Response** `200 OK`:
```json
{
  "similar_ideas": [
    {
      "id": "uuid",
      "title": "string",
      "similarity_score": 0.65
    }
  ]
}
```

---

### POST /api/v1/ideas/{ideaID}/vote

Toggle vote on an idea.

**Auth**: Any authenticated user (RequireViewer)

**Request**: Empty body

**Response** `200 OK`:
```json
{
  "voted": true,
  "vote_count": 13
}
```

`voted: true` means vote was added; `voted: false` means vote was removed (toggle).

---

### POST /api/v1/ideas/{ideaID}/advance

Advance idea to next pipeline stage.

**Auth**: Editor or Admin (RequireEditor)

**Request**:
```json
{
  "rationale": "string (required)"
}
```

**Response** `200 OK`: Full idea object with updated stage and new stage_history entry.

**Side effects**: When advancing from P1→P2, an experiment record is created and `experiment_id` is set.

**Errors**: `400` missing rationale or already at P4, `403` not authorized, `404` not found

---

### POST /api/v1/ideas/{ideaID}/regress

Return idea to a previous pipeline stage.

**Auth**: Editor or Admin (RequireEditor)

**Request**:
```json
{
  "target_stage": "p1_ideation (required, must be lower than current)",
  "rationale": "string (required)"
}
```

**Response** `200 OK`: Full idea object with updated stage.

**Errors**: `400` invalid target stage or missing rationale, `403`, `404`

---

### POST /api/v1/ideas/{ideaID}/fast-track

Fast-track idea directly to a target stage (admin only).

**Auth**: Admin only (RequireAdmin)

**Request**:
```json
{
  "target_stage": "p2_hypothesis | p3_mvp | p4_productization (required)",
  "rationale": "string (required)"
}
```

**Response** `200 OK`: Full idea object with updated stage, `is_leadership_sponsored: true`.

**Side effects**: If target includes P2 or beyond and no experiment exists, creates experiment.

**Errors**: `400` invalid target, `403` not admin, `404`

---

### GET /api/v1/ideas/{ideaID}/comments

List comments on an idea.

**Auth**: Any authenticated user (RequireViewer)

**Query params**: `page` (default 1), `per_page` (default 20)

**Response** `200 OK`:
```json
{
  "comments": [
    {
      "id": "uuid",
      "idea_id": "uuid",
      "author_id": "string",
      "author_name": "string",
      "parent_id": null,
      "content": "string",
      "is_deleted": false,
      "replies": [
        {
          "id": "uuid",
          "author_id": "string",
          "author_name": "string",
          "parent_id": "uuid",
          "content": "reply text",
          "is_deleted": false,
          "created_at": "ISO 8601",
          "updated_at": "ISO 8601"
        }
      ],
      "created_at": "ISO 8601",
      "updated_at": "ISO 8601"
    }
  ],
  "total": 8,
  "page": 1,
  "per_page": 20
}
```

---

### POST /api/v1/ideas/{ideaID}/comments

Create a comment on an idea.

**Auth**: Any authenticated user (RequireViewer)

**Request**:
```json
{
  "content": "string (required, max 5000 chars)",
  "parent_id": "uuid (optional, for replies)"
}
```

**Response** `201 Created`: Comment object

---

### DELETE /api/v1/ideas/{ideaID}/comments/{commentID}

Soft-delete a comment.

**Auth**: Comment author, Editor, or Admin

**Response** `204 No Content`

---

### GET /api/v1/ideas/categories

List idea categories.

**Auth**: Any authenticated user (RequireViewer)

**Response** `200 OK`:
```json
{
  "categories": [
    {
      "id": "uuid",
      "name": "Cost Reduction",
      "display_order": 1,
      "is_active": true
    }
  ]
}
```

---

### POST /api/v1/ideas/categories

Create a new category.

**Auth**: Admin only (RequireAdmin)

**Request**:
```json
{
  "name": "string (required)",
  "display_order": 0
}
```

**Response** `201 Created`: Category object

---

### PATCH /api/v1/ideas/categories/{categoryID}

Rename or reorder a category.

**Auth**: Admin only (RequireAdmin)

**Request**:
```json
{
  "name": "string (optional)",
  "display_order": 2
}
```

**Response** `200 OK`: Category object

---

### GET /api/v1/ideas/pipeline-summary

Pipeline overview for dashboard.

**Auth**: Any authenticated user (RequireViewer)

**Response** `200 OK`:
```json
{
  "stages": [
    { "stage": "p1_ideation", "display_name": "P1 — Ideation", "count": 15 },
    { "stage": "p2_hypothesis", "display_name": "P2 — Hypothesis Validation", "count": 8 },
    { "stage": "p3_mvp", "display_name": "P3 — MVP", "count": 3 },
    { "stage": "p4_productization", "display_name": "P4 — Productization", "count": 1 }
  ],
  "total_ideas": 27,
  "total_votes": 142
}
```
