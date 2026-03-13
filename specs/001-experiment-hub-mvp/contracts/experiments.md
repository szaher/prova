# API Contract: Experiments

**Base path**: `/api/v1/experiments`

## POST /api/v1/experiments

Create a new experiment.

**Auth**: Editor, Admin
**Request body**:
```json
{
  "title": "string (required, max 255)",
  "problem_statement": "string (required)",
  "team": "string (required)",
  "hypothesis": {
    "statement": "string (required)",
    "success_criteria": "string (required)",
    "failure_criteria": "string (required)"
  },
  "intended_review_date": "date (optional, ISO 8601)"
}
```

**Response 201**:
```json
{
  "id": "uuid",
  "title": "string",
  "problem_statement": "string",
  "team": "string",
  "owner_id": "string (set to authenticated user)",
  "owner_name": "string",
  "status": "proposed",
  "review_state": "draft",
  "hypothesis": { "statement": "...", "success_criteria": "...", "failure_criteria": "..." },
  "intended_review_date": "date|null",
  "created_at": "timestamptz",
  "updated_at": "timestamptz"
}
```

**Response 409**: Duplicate detected. Body includes `similar_experiments[]` with id, title, similarity_score.

**Response 422**: Validation errors.

## GET /api/v1/experiments

List all experiments (portfolio data).

**Auth**: Viewer, Editor, Admin
**Query params**:
- `team` (string, optional) - filter by team
- `owner_id` (string, optional) - filter by owner
- `status` (enum, optional) - filter by status
- `review_state` (enum, optional) - filter by review state
- `sort` (string, optional) - field to sort by (default: `updated_at`)
- `order` (asc|desc, optional) - sort direction (default: `desc`)
- `page` (int, optional, default 1)
- `per_page` (int, optional, default 50, max 200)

**Response 200**:
```json
{
  "experiments": [
    {
      "id": "uuid",
      "title": "string",
      "owner_name": "string",
      "team": "string",
      "status": "enum",
      "review_state": "enum",
      "composite_score": "number|null",
      "total_spend": "number",
      "evidence_completeness": {
        "has_hypothesis": true,
        "has_baseline_metric": true,
        "has_target_metric": true,
        "has_current_metric": false,
        "has_artifacts": false,
        "has_decision": false
      },
      "latest_decision": "enum|null",
      "is_stale": false,
      "is_incomplete": false,
      "updated_at": "timestamptz"
    }
  ],
  "total": 42,
  "page": 1,
  "per_page": 50
}
```

## GET /api/v1/experiments/:id

Get full experiment detail.

**Auth**: Viewer, Editor, Admin

**Response 200**: Full experiment record including nested hypothesis, metrics[], spend_records[], artifacts[], decisions[], score, history[].

## PATCH /api/v1/experiments/:id

Update experiment fields.

**Auth**: Editor (own experiments), Admin (any experiment)
**Request body** (partial update):
```json
{
  "title": "string (optional)",
  "problem_statement": "string (optional)",
  "team": "string (optional)",
  "owner_id": "string (optional, Admin only)",
  "status": "string (optional, validated against state machine)",
  "review_state": "string (optional)",
  "intended_review_date": "date (optional)",
  "reopen_rationale": "string (required if status transition is closed > proposed)"
}
```

**Response 200**: Updated experiment.
**Response 409**: Invalid state transition.
**Response 422**: Validation errors (e.g., missing reopen_rationale).

## GET /api/v1/experiments/:id/duplicates

Check for similar experiments.

**Auth**: Viewer, Editor, Admin
**Query params**:
- `threshold` (float, optional, default 0.3) - similarity threshold

**Response 200**:
```json
{
  "similar_experiments": [
    { "id": "uuid", "title": "string", "similarity_score": 0.85 }
  ]
}
```
