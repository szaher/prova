# API Contract: Webhooks

**Base path**: `/api/v1/webhooks`

## Inbound Webhook Endpoints

### POST /api/v1/webhooks/github

Receive GitHub webhook events.

**Auth**: HMAC-SHA256 signature verification via `X-Hub-Signature-256` header.
**Request body**: GitHub webhook payload (JSON).

**Processing**:
1. Verify HMAC signature against the secret configured in the WebhookMapping.
2. Extract `repository.full_name` from payload.
3. Look up active WebhookMapping with `source_type=github` and matching `source_identifier`.
4. If no mapping found, log the unmatched event and return 200 (no-op).
5. Apply `field_mappings` to update the linked experiment's fields.
6. Create a HistoryEntry with `entry_type=webhook_update` and `changed_by=webhook:github`.

**Response 200**: `{ "status": "processed" }` or `{ "status": "no_mapping" }`
**Response 401**: Invalid signature.

### POST /api/v1/webhooks/jira

Receive Jira webhook events.

**Auth**: HMAC signature or shared secret header verification.
**Request body**: Jira webhook payload (JSON).

**Processing**: Same flow as GitHub, using `issue.fields.project.key` as `source_identifier`.

**Response 200**: `{ "status": "processed" }` or `{ "status": "no_mapping" }`
**Response 401**: Invalid signature.

## Webhook Mapping Management

### POST /api/v1/experiments/:id/webhook-mappings

Create a webhook mapping for an experiment (FR-027).

**Auth**: Editor, Admin
**Request body**:
```json
{
  "source_type": "github|jira (required)",
  "source_identifier": "string (required, e.g., 'org/repo' or 'PROJECT-KEY')",
  "field_mappings": {
    "on_pr_merged": { "update_status": "active" },
    "on_issue_closed": { "update_metric": { "metric_name": "completion_rate", "value_field": "fields.customfield_10001" } }
  },
  "secret_ref": "string (required, K8s secret name)"
}
```

**Response 201**: Created mapping.
**Response 422**: Invalid source_type or missing fields.

### GET /api/v1/experiments/:id/webhook-mappings

List webhook mappings for an experiment.

**Auth**: Editor, Admin

**Response 200**: Array of webhook mappings.

### DELETE /api/v1/experiments/:id/webhook-mappings/:mapping_id

Deactivate a webhook mapping.

**Auth**: Editor, Admin

**Response 204**: Mapping deactivated (soft delete via `is_active=false`).
