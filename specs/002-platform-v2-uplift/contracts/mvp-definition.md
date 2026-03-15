# API Contract: MVP Definition

**Base path**: `/api/v1/experiments/{experimentID}/mvp`

## GET /items

List MVP feature items for an experiment. Requires viewer role.

**Response 200**:
```json
{
  "items": [
    {
      "id": "uuid",
      "experiment_id": "uuid",
      "name": "User authentication",
      "description": "Implement OIDC-based login flow",
      "priority": "must_have",
      "acceptance_criteria": "Users can log in via SSO and see their name in the nav bar",
      "is_completed": true,
      "is_in_scope": true,
      "sort_order": 1,
      "created_at": "2026-03-14T10:00:00Z",
      "updated_at": "2026-03-14T12:00:00Z"
    }
  ],
  "summary": {
    "total": 8,
    "must_have": 3,
    "should_have": 3,
    "nice_to_have": 2,
    "completed": 5,
    "completion_percentage": 83.3,
    "out_of_scope": 2
  }
}
```

## POST /items

Create an MVP feature item. Requires editor role.

**Request Body**:
```json
{
  "name": "User authentication",
  "description": "Implement OIDC-based login flow",
  "priority": "must_have",
  "acceptance_criteria": "Users can log in via SSO",
  "is_in_scope": true,
  "sort_order": 1
}
```

| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| name | string | yes | 1-200 characters |
| description | string | no | Max 2000 characters |
| priority | string | yes | must_have, should_have, nice_to_have |
| acceptance_criteria | string | no | Max 2000 characters |
| is_in_scope | boolean | no | Default: true |
| sort_order | integer | no | Default: 0 |

**Response 201**: Created item.
**Response 422**: Validation error.

## PATCH /items/{itemID}

Update an MVP feature item. Requires editor role.

**Request Body** (all fields optional):
```json
{
  "name": "Updated name",
  "is_completed": true,
  "sort_order": 2
}
```

**Response 200**: Updated item.
**Response 404**: Item not found.

## DELETE /items/{itemID}

Delete an MVP feature item. Requires editor role.

**Response 204**: Item deleted.
**Response 404**: Item not found.
