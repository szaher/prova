# API Contract: Comments

**Base path**: `/api/v1/experiments/{experimentID}`

## POST /comments

Create a comment on an experiment. Requires viewer role or above.

**Request Body**:
```json
{
  "content": "This looks promising based on the Q1 results.",
  "parent_id": null
}
```

| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| content | string | yes | 1-5000 characters |
| parent_id | string (UUID) | no | Must reference existing comment on same experiment |

**Response 201**:
```json
{
  "id": "uuid",
  "experiment_id": "uuid",
  "author_id": "oidc-sub-123",
  "author_name": "Jane Doe",
  "parent_id": null,
  "content": "This looks promising based on the Q1 results.",
  "is_deleted": false,
  "created_at": "2026-03-14T10:30:00Z",
  "replies": []
}
```

**Response 422**: Content too long or parent_id invalid.

## GET /comments

List comments for an experiment. Requires viewer role.

**Query Parameters**:
| Param | Type | Required | Description |
|-------|------|----------|-------------|
| page | integer | no | Page number (default: 1) |
| per_page | integer | no | Items per page (default: 50, max: 100) |

**Response 200**:
```json
{
  "comments": [
    {
      "id": "uuid",
      "experiment_id": "uuid",
      "author_id": "oidc-sub-123",
      "author_name": "Jane Doe",
      "parent_id": null,
      "content": "This looks promising...",
      "is_deleted": false,
      "created_at": "2026-03-14T10:30:00Z",
      "replies": [
        {
          "id": "uuid",
          "author_id": "oidc-sub-456",
          "author_name": "John Smith",
          "parent_id": "parent-uuid",
          "content": "Agreed, the metrics are strong.",
          "is_deleted": false,
          "created_at": "2026-03-14T11:00:00Z"
        }
      ]
    }
  ],
  "total": 15,
  "page": 1,
  "per_page": 50
}
```

## DELETE /comments/{commentID}

Soft-delete a comment. Requires the comment author or admin role. Records deletion in audit log.

**Response 204**: Comment soft-deleted.
**Response 403**: Not the author or admin.
**Response 404**: Comment not found.
