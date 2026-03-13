# API Contract: Decisions, Metrics, Spend, Artifacts

## Decisions

### POST /api/v1/experiments/:id/decisions

Record a decision for an experiment.

**Auth**: Editor, Admin
**Request body**:
```json
{
  "decision_type": "stop|continue|standardize|productize (required)",
  "rationale": "string (required, non-empty)"
}
```

**Response 201**: Created decision record.
**Response 422**: Missing rationale or invalid decision type.

### GET /api/v1/experiments/:id/decisions

List decision history for an experiment (FR-018).

**Auth**: Viewer, Editor, Admin

**Response 200**: Array of decision records ordered by created_at desc.

## Metrics

### POST /api/v1/experiments/:id/metrics

Add a metric to an experiment.

**Auth**: Editor, Admin
**Request body**:
```json
{
  "name": "string (required)",
  "unit": "string (required)",
  "baseline_value": "number (optional)",
  "target_value": "number (optional)",
  "current_value": "number (optional)",
  "measurement_description": "string (optional)"
}
```

**Response 201**: Created metric.

### PATCH /api/v1/experiments/:id/metrics/:metric_id

Update metric values (e.g., current_value during experiment execution).

**Auth**: Editor, Admin
**Request body**: Partial update of metric fields.

**Response 200**: Updated metric.

## Spend Records

### POST /api/v1/experiments/:id/spend

Record spend against an experiment.

**Auth**: Editor, Admin
**Request body**:
```json
{
  "amount": "number (required, > 0)",
  "currency": "string (optional, default USD)",
  "description": "string (optional)",
  "recorded_date": "date (required, ISO 8601)"
}
```

**Response 201**: Created spend record.

### GET /api/v1/experiments/:id/spend

List all spend records for an experiment.

**Auth**: Viewer, Editor, Admin

**Response 200**: Array of spend records ordered by recorded_date desc. Includes `total_spend` summary.

## Artifacts

### POST /api/v1/experiments/:id/artifacts

Link an artifact to an experiment.

**Auth**: Editor, Admin
**Request body**:
```json
{
  "title": "string (required)",
  "artifact_type": "document|demo|repository|dashboard|report (required)",
  "url": "string (required, valid URL)"
}
```

**Response 201**: Created artifact.
**Response 422**: Invalid URL or missing fields.

### DELETE /api/v1/experiments/:id/artifacts/:artifact_id

Remove an artifact link.

**Auth**: Editor, Admin

**Response 204**: Deleted.

## Scoring

### PUT /api/v1/experiments/:id/score

Set or update the score for an experiment.

**Auth**: Editor, Admin
**Request body**:
```json
{
  "impact": "int (1-5, required)",
  "feasibility": "int (1-5, required)",
  "evidence_strength": "int (1-5, required)",
  "strategic_alignment": "int (1-5, required)",
  "cost_efficiency": "int (1-5, required)"
}
```

**Response 200**: Score record with computed composite_score.

## History

### GET /api/v1/experiments/:id/history

Full audit trail for an experiment (FR-006).

**Auth**: Viewer, Editor, Admin
**Query params**:
- `entry_type` (enum, optional) - filter by type
- `page`, `per_page` - pagination

**Response 200**: Array of history entries ordered by created_at desc.
