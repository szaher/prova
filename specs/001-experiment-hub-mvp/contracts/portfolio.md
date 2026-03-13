# API Contract: Portfolio & Dashboard

**Base path**: `/api/v1/portfolio`

## GET /api/v1/portfolio/summary

One-page portfolio summary for leadership review (FR-020, SC-002).

**Auth**: Viewer, Editor, Admin

**Response 200**:
```json
{
  "generated_at": "timestamptz",
  "kpis": {
    "total_experiments": 42,
    "active_experiments": 18,
    "experiments_missing_baseline": 5,
    "experiments_missing_owner": 0,
    "total_recorded_spend": 125000.00,
    "spend_currency": "USD",
    "decision_breakdown": {
      "stop": 3,
      "continue": 8,
      "standardize": 2,
      "productize": 1,
      "pending": 28
    },
    "median_cycle_time_days": 34,
    "stale_experiments": 4,
    "incomplete_experiments": 7
  },
  "experiments": [
    {
      "id": "uuid",
      "title": "string",
      "owner_name": "string",
      "team": "string",
      "status": "enum",
      "composite_score": "number|null",
      "total_spend": "number",
      "latest_decision": "enum|null",
      "is_stale": false,
      "is_incomplete": false,
      "flags": ["missing_baseline", "missing_owner"]
    }
  ]
}
```

## GET /api/v1/portfolio/review-export

Monthly review output as HTML (SC-008).

**Auth**: Viewer, Editor, Admin
**Query params**:
- `format` (html|json, optional, default html)
- `period_start` (date, optional, default first of current month)
- `period_end` (date, optional, default today)

**Response 200** (format=html): Print-friendly HTML page with KPIs, experiment summary table, decision log, and flagged issues.

**Response 200** (format=json): Same data as `/summary` plus period-scoped decision log and changes.
