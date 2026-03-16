# API Contract: Timeline Endpoints

Base path: `/api/v1/timeline`

All endpoints require authentication (existing middleware). All roles (viewer, editor, admin) have read access.

---

## GET /api/v1/timeline/activity

Returns a paginated list of activity events in reverse chronological order.

### Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| event_type | string | (all) | Filter by event type: `experiment_created`, `status_changed`, `decision_recorded`, `spend_added`, `artifact_added`, `owner_changed`, `idea_submitted`, `idea_stage_transition`, `idea_vote_milestone`, `metric_updated` |
| entity_type | string | (all) | Filter by entity type: `experiment` or `idea` |
| from | string (ISO date) | (none) | Start of time range (inclusive) |
| to | string (ISO date) | (none) | End of time range (inclusive) |
| page | integer | 1 | Page number |
| per_page | integer | 25 | Items per page (max 100) |

### Response 200

```json
{
  "events": [
    {
      "id": "uuid",
      "event_type": "status_changed",
      "entity_type": "experiment",
      "entity_id": "uuid",
      "entity_title": "LLM-Powered Customer Support Agent",
      "actor_id": "sarah-chen",
      "actor_name": "Sarah Chen",
      "summary": "Changed status from proposed to active",
      "metadata": { "from": "proposed", "to": "active" },
      "created_at": "2026-03-10T14:30:00Z"
    }
  ],
  "page": 1,
  "per_page": 25,
  "total": 142
}
```

---

## GET /api/v1/timeline/lifecycle

Returns experiment lifecycle data for Gantt-style rendering.

### Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| status | string | (all) | Filter by current experiment status |
| team | string | (all) | Filter by team name |
| sort | string | start_date | Sort by: `start_date`, `duration`, `status`, `team` |
| order | string | asc | Sort order: `asc` or `desc` |

### Response 200

```json
{
  "experiments": [
    {
      "id": "uuid",
      "title": "LLM-Powered Customer Support Agent",
      "owner_name": "Sarah Chen",
      "team": "AI Platform",
      "status": "active",
      "created_at": "2026-01-15T10:00:00Z",
      "decided_at": null,
      "decision_outcome": null,
      "duration_days": 59,
      "segments": [
        {
          "status": "proposed",
          "started_at": "2026-01-15T10:00:00Z",
          "ended_at": "2026-01-22T09:00:00Z"
        },
        {
          "status": "active",
          "started_at": "2026-01-22T09:00:00Z",
          "ended_at": null
        }
      ]
    }
  ],
  "total": 11
}
```

---

## GET /api/v1/timeline/pipeline

Returns idea pipeline progression data with stage dwell times.

### Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| category_id | string (UUID) | (all) | Filter by idea category |
| include_archived | boolean | false | Include archived ideas |

### Response 200

```json
{
  "ideas": [
    {
      "id": "uuid",
      "title": "Automated Model Performance Monitoring",
      "category_name": "Operational Efficiency",
      "current_stage": "p1_ideation",
      "is_leadership_sponsored": false,
      "created_at": "2026-03-05T02:00:00Z",
      "stages": [
        {
          "stage": "p1_ideation",
          "entered_at": "2026-03-05T02:00:00Z",
          "exited_at": null,
          "dwell_days": 10,
          "is_stalled": false
        }
      ]
    }
  ],
  "aggregate": {
    "avg_dwell_days": {
      "p1_ideation": 18.5,
      "p2_hypothesis": 12.0,
      "p3_mvp": 25.0,
      "p4_productization": 0
    },
    "count_per_stage": {
      "p1_ideation": 2,
      "p2_hypothesis": 1,
      "p3_mvp": 1,
      "p4_productization": 0
    },
    "throughput_p4_last_90_days": 0
  },
  "total": 4
}
```
