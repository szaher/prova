# API Contract: Authentication & Authorization

## Authentication Flow

1. Frontend redirects unauthenticated users to the organization's OIDC provider.
2. OIDC provider returns an authorization code.
3. Backend exchanges the code for ID token + access token via `/api/v1/auth/callback`.
4. Backend issues a session cookie (HttpOnly, Secure, SameSite=Strict) containing a signed JWT with the user's IdP subject, display name, and role.
5. Subsequent API requests include the session cookie. Backend validates the JWT on each request.

### POST /api/v1/auth/callback

OIDC callback endpoint.

**Request**: Authorization code from IdP redirect.
**Response 302**: Redirect to frontend with session cookie set.

### GET /api/v1/auth/me

Return current user info.

**Auth**: Any authenticated user.
**Response 200**:
```json
{
  "subject_id": "string",
  "display_name": "string",
  "role": "admin|editor|viewer"
}
```

### POST /api/v1/auth/logout

Clear session.

**Response 204**: Session cookie cleared.

## Authorization Matrix

| Action | Viewer | Editor | Admin |
|--------|--------|--------|-------|
| View portfolio / experiments | Y | Y | Y |
| View experiment detail | Y | Y | Y |
| View history / decisions | Y | Y | Y |
| Create experiment | - | Y | Y |
| Update own experiment | - | Y | Y |
| Update any experiment | - | - | Y |
| Assign/change owner | - | - | Y |
| Record decision | - | Y | Y |
| Add/remove metrics | - | Y | Y |
| Add/remove spend | - | Y | Y |
| Add/remove artifacts | - | Y | Y |
| Score experiment | - | Y | Y |
| Configure webhook mappings | - | Y | Y |
| Manage users / roles | - | - | Y |
| Configure score weights | - | - | Y |
| Generate review export | Y | Y | Y |

## Admin Endpoints

### GET /api/v1/admin/users

List all users and roles.

**Auth**: Admin

### PUT /api/v1/admin/users/:subject_id/role

Update a user's role.

**Auth**: Admin
**Request body**:
```json
{
  "role": "admin|editor|viewer (required)"
}
```

**Response 200**: Updated user.

### GET /api/v1/admin/score-weights

Get current scoring dimension weights.

**Auth**: Admin

### PUT /api/v1/admin/score-weights

Update scoring dimension weights. Triggers recomputation of all composite scores.

**Auth**: Admin
**Request body**:
```json
{
  "impact": 1.0,
  "feasibility": 1.0,
  "evidence_strength": 1.5,
  "strategic_alignment": 1.0,
  "cost_efficiency": 0.8
}
```

**Response 200**: Updated weights.
