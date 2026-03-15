# API Contract: Business Analysis

**Base path**: `/api/v1/experiments/{experimentID}/business`

All endpoints require editor role for writes, viewer role for reads.

## Market Analysis

### GET /market-analysis

**Response 200** (if exists):
```json
{
  "id": "uuid",
  "experiment_id": "uuid",
  "tam_value": 5000000000,
  "tam_source": "Gartner 2025 report",
  "tam_confidence": "high",
  "sam_value": 500000000,
  "sam_source": "Internal market research",
  "sam_confidence": "medium",
  "som_value": 25000000,
  "som_source": "Sales team estimate",
  "som_confidence": "low",
  "currency": "USD",
  "assessed_at": "2026-03-01",
  "created_at": "2026-03-14T10:00:00Z",
  "updated_at": "2026-03-14T10:00:00Z"
}
```

**Response 404**: No market analysis defined.

### PUT /market-analysis

Create or update market analysis (upsert). Requires editor role.

**Request Body**:
```json
{
  "tam_value": 5000000000,
  "tam_source": "Gartner 2025 report",
  "tam_confidence": "high",
  "sam_value": 500000000,
  "sam_source": "Internal market research",
  "sam_confidence": "medium",
  "som_value": 25000000,
  "som_source": "Sales team estimate",
  "som_confidence": "low",
  "currency": "USD",
  "assessed_at": "2026-03-01"
}
```

**Valid confidence levels**: `high`, `medium`, `low`

**Response 200**: Saved market analysis.

## GTM Strategy

### GET /gtm-strategy

**Response 200** (if exists):
```json
{
  "id": "uuid",
  "experiment_id": "uuid",
  "target_audience": "Enterprise AI teams with 10+ data scientists",
  "value_proposition": "Reduce experiment-to-production time by 60%",
  "channels": ["direct sales", "partner network", "developer community"],
  "pricing_model": "Per-seat SaaS, $50/user/month",
  "key_partnerships": ["AWS", "Databricks"],
  "launch_timeline_start": "2026-06-01",
  "launch_timeline_end": "2026-09-01",
  "readiness_level": "in_progress",
  "created_at": "2026-03-14T10:00:00Z",
  "updated_at": "2026-03-14T10:00:00Z"
}
```

### PUT /gtm-strategy

Create or update (upsert). Requires editor role.

**Valid readiness_level**: `draft`, `in_progress`, `ready`

**Response 200**: Saved GTM strategy.

## ROI Projection

### GET /roi-projection

**Response 200** (if exists):
```json
{
  "id": "uuid",
  "experiment_id": "uuid",
  "costs": [
    {"category": "development", "description": "Engineering team (6 months)", "amount": 600000},
    {"category": "infrastructure", "description": "Cloud hosting", "amount": 24000},
    {"category": "operations", "description": "Support staff", "amount": 120000}
  ],
  "benefits": [
    {"category": "revenue", "description": "SaaS subscriptions (Year 1)", "amount": 500000},
    {"category": "cost_savings", "description": "Reduced manual experiment tracking", "amount": 200000}
  ],
  "payback_period_months": 14,
  "discount_rate": 0.1,
  "npv": 350000,
  "currency": "USD",
  "projection_date": "2026-03-01",
  "created_at": "2026-03-14T10:00:00Z",
  "updated_at": "2026-03-14T10:00:00Z"
}
```

### PUT /roi-projection

Create or update (upsert). Requires editor role.

**Valid cost categories**: `development`, `infrastructure`, `operations`, `other`
**Valid benefit categories**: `revenue`, `cost_savings`, `efficiency_gains`, `other`

**Response 200**: Saved ROI projection.

## Competitive Analysis

### GET /competitive-entries

**Response 200**:
```json
{
  "entries": [
    {
      "id": "uuid",
      "experiment_id": "uuid",
      "competitor_name": "CompetitorX",
      "description": "Enterprise AI platform",
      "feature_scores": {
        "ease_of_use": 4,
        "scalability": 5,
        "cost": 2,
        "integration": 3
      },
      "created_at": "2026-03-14T10:00:00Z",
      "updated_at": "2026-03-14T10:00:00Z"
    }
  ]
}
```

### POST /competitive-entries

Add a competitor. Requires editor role.

**Response 201**: Created entry.

### PATCH /competitive-entries/{entryID}

Update a competitor entry. Requires editor role.

**Response 200**: Updated entry.

### DELETE /competitive-entries/{entryID}

Remove a competitor. Requires editor role.

**Response 204**: Deleted.

## Risk Assessment

### GET /risk-entries

**Response 200**:
```json
{
  "entries": [
    {
      "id": "uuid",
      "experiment_id": "uuid",
      "category": "technical",
      "description": "Model accuracy may not meet production threshold",
      "likelihood": 3,
      "impact": 5,
      "risk_score": 15,
      "mitigation": "Implement A/B testing with fallback to rule-based system",
      "created_at": "2026-03-14T10:00:00Z",
      "updated_at": "2026-03-14T10:00:00Z"
    }
  ],
  "summary": {
    "total_risks": 4,
    "critical_risks": 1,
    "high_risks": 2,
    "medium_risks": 1,
    "low_risks": 0
  }
}
```

Risk levels: critical (score >= 20), high (score >= 12), medium (score >= 6), low (score < 6).

### POST /risk-entries

Add a risk. Requires editor role.

| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| category | string | yes | technical, market, regulatory, operational |
| description | string | yes | Max 2000 characters |
| likelihood | integer | yes | 1-5 |
| impact | integer | yes | 1-5 |
| mitigation | string | no | Max 5000 characters |

**Response 201**: Created entry (risk_score auto-computed).

### PATCH /risk-entries/{entryID}

Update a risk. Requires editor role.

**Response 200**: Updated entry.

### DELETE /risk-entries/{entryID}

Remove a risk. Requires editor role.

**Response 204**: Deleted.
