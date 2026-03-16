# Quickstart: Portfolio Timeline Views

## Integration Scenarios

### 1. Activity Feed — View Recent Events

**Endpoint**: `GET /api/v1/timeline/activity`

```bash
# Fetch latest 25 events
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/timeline/activity

# Filter by event type
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/activity?event_type=status_changed"

# Filter by time range
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/activity?from=2026-03-01&to=2026-03-15"

# Filter by entity type
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/activity?entity_type=experiment"

# Paginate
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/activity?page=2&per_page=50"
```

**Expected Response** (200):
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

### 2. Experiment Lifecycle Timeline — Gantt View

**Endpoint**: `GET /api/v1/timeline/lifecycle`

```bash
# All experiments
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/timeline/lifecycle

# Filter by status
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/lifecycle?status=active"

# Sort by duration descending
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/lifecycle?sort=duration&order=desc"

# Filter by team
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/lifecycle?team=AI%20Platform"
```

**Expected Response** (200):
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

### 3. Pipeline Progression Timeline — Idea Stages

**Endpoint**: `GET /api/v1/timeline/pipeline`

```bash
# All ideas
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/timeline/pipeline

# Filter by category
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/pipeline?category_id=uuid"

# Include archived ideas
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/timeline/pipeline?include_archived=true"
```

**Expected Response** (200):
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

## Frontend Navigation

The Timeline page is accessible at `/timeline` and defaults to the Activity Feed tab. Users switch between views using tabs:

1. **Activity** — reverse-chronological event stream with type/time filters
2. **Lifecycle** — Gantt-style experiment bars with status segments, sortable
3. **Pipeline** — idea stage progression with dwell times and aggregate stats

## Event Types

| Event Type | Entity | Trigger |
|-----------|--------|---------|
| `experiment_created` | experiment | New experiment registered |
| `status_changed` | experiment | Experiment status updated |
| `decision_recorded` | experiment | Decision (Stop/Continue/Standardize/Productize) recorded |
| `spend_added` | experiment | Spend record created |
| `artifact_added` | experiment | Artifact attached |
| `owner_changed` | experiment | Ownership transferred |
| `idea_submitted` | idea | New idea submitted |
| `idea_stage_transition` | idea | Idea moved between pipeline stages |
| `idea_vote_milestone` | idea | Idea crosses vote threshold |
| `metric_updated` | experiment | Metric value recorded |
