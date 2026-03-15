# API Contract: Users

**Base path**: `/api/v1`

## GET /admin/users

List all registered users. Requires admin role.

**Query Parameters**:
| Param | Type | Required | Description |
|-------|------|----------|-------------|
| search | string | no | Filter by display_name or email (case-insensitive partial match) |
| role | string | no | Filter by role (admin, editor, viewer) |
| active | boolean | no | Filter by active status (default: all) |

**Response 200**:
```json
{
  "users": [
    {
      "id": "uuid",
      "subject_id": "oidc-sub-123",
      "display_name": "Jane Doe",
      "email": "jane@example.com",
      "role": "editor",
      "is_active": true,
      "last_login_at": "2026-03-14T10:30:00Z",
      "created_at": "2026-03-01T08:00:00Z",
      "updated_at": "2026-03-14T10:30:00Z"
    }
  ]
}
```

## PUT /admin/users/{subjectID}/role

Update a user's role. Requires admin role.

**Request Body**:
```json
{
  "role": "editor"
}
```

**Response 200**: Updated user object.
**Response 422**: Invalid role value.
**Response 404**: User not found.

## PUT /admin/users/{subjectID}/active

Activate or deactivate a user. Requires admin role.

**Request Body**:
```json
{
  "is_active": false
}
```

**Response 200**: Updated user object.
