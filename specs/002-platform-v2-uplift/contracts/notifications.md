# API Contract: Notifications

**Base path**: `/api/v1`

## GET /notifications/preferences

Get current user's notification preferences. Requires viewer role.

**Response 200**:
```json
{
  "preferences": [
    {
      "channel": "email",
      "event_type": "status_change",
      "enabled": true
    },
    {
      "channel": "email",
      "event_type": "decision",
      "enabled": true
    },
    {
      "channel": "slack",
      "event_type": "comment",
      "enabled": false
    }
  ]
}
```

## PUT /notifications/preferences

Update current user's notification preferences. Requires viewer role.

**Request Body**:
```json
{
  "preferences": [
    {
      "channel": "email",
      "event_type": "status_change",
      "enabled": true
    },
    {
      "channel": "slack",
      "event_type": "decision",
      "enabled": true
    }
  ]
}
```

**Valid channels**: `email`, `slack`, `digest`
**Valid event_types**: `status_change`, `decision`, `comment`, `metric_update`, `ownership_change`, `stale_warning`

**Response 200**: Updated preferences list.
**Response 422**: Invalid channel or event_type.

## GET /admin/notifications/config

Get system-level notification configuration. Requires admin role.

**Response 200**:
```json
{
  "slack_enabled": true,
  "slack_default_channel": "#ai-experiments",
  "email_enabled": true,
  "digest_enabled": true,
  "digest_schedule": "0 9 * * 1"
}
```

## PUT /admin/notifications/config

Update system-level notification configuration. Requires admin role.

**Request Body**:
```json
{
  "slack_default_channel": "#ai-experiments",
  "digest_schedule": "0 9 * * 1"
}
```

Note: Slack token and SMTP credentials are managed via environment variables, not this API.

**Response 200**: Updated configuration.
