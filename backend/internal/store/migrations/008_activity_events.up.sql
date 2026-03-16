-- Activity Events table for portfolio timeline
CREATE TABLE IF NOT EXISTS activity_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    entity_title TEXT NOT NULL,
    actor_id TEXT NOT NULL,
    actor_name TEXT NOT NULL,
    summary TEXT NOT NULL,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS activity_events_created_at_idx ON activity_events (created_at DESC);
CREATE INDEX IF NOT EXISTS activity_events_entity_idx ON activity_events (entity_type, entity_id);
CREATE INDEX IF NOT EXISTS activity_events_event_type_idx ON activity_events (event_type);

-- Backfill: experiment_created (first status_change entry per experiment = creation)
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'experiment_created',
    'experiment',
    e.id,
    e.title,
    COALESCE(h.changed_by, e.owner_id),
    COALESCE(u.display_name, e.owner_name),
    'Created experiment: ' || e.title,
    '{}',
    e.created_at
FROM experiments e
LEFT JOIN LATERAL (
    SELECT changed_by, created_at
    FROM history_entries
    WHERE experiment_id = e.id
    ORDER BY created_at ASC
    LIMIT 1
) h ON true
LEFT JOIN users u ON u.subject_id = COALESCE(h.changed_by, e.owner_id)
ON CONFLICT DO NOTHING;

-- Backfill: status_changed
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'status_changed',
    'experiment',
    e.id,
    e.title,
    h.changed_by,
    COALESCE(u.display_name, h.changed_by),
    'Changed status of ' || e.title,
    jsonb_build_object(
        'from', h.previous_value->>'status',
        'to', h.new_value->>'status'
    ),
    h.created_at
FROM history_entries h
JOIN experiments e ON e.id = h.experiment_id
LEFT JOIN users u ON u.subject_id = h.changed_by
WHERE h.entry_type = 'status_change';

-- Backfill: owner_changed
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'owner_changed',
    'experiment',
    e.id,
    e.title,
    h.changed_by,
    COALESCE(u.display_name, h.changed_by),
    'Changed owner of ' || e.title,
    jsonb_build_object(
        'from_owner', h.previous_value->>'owner_name',
        'to_owner', h.new_value->>'owner_name'
    ),
    h.created_at
FROM history_entries h
JOIN experiments e ON e.id = h.experiment_id
LEFT JOIN users u ON u.subject_id = h.changed_by
WHERE h.entry_type = 'owner_change';

-- Backfill: metric_updated
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'metric_updated',
    'experiment',
    e.id,
    e.title,
    h.changed_by,
    COALESCE(u.display_name, h.changed_by),
    'Updated metric for ' || e.title,
    jsonb_build_object(
        'metric_name', h.new_value->>'metric_name'
    ),
    h.created_at
FROM history_entries h
JOIN experiments e ON e.id = h.experiment_id
LEFT JOIN users u ON u.subject_id = h.changed_by
WHERE h.entry_type = 'metric_update';

-- Backfill: decision_recorded
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'decision_recorded',
    'experiment',
    e.id,
    e.title,
    d.reviewer_id,
    d.reviewer_name,
    'Recorded decision: ' || d.decision_type || ' for ' || e.title,
    jsonb_build_object('outcome', d.decision_type),
    d.created_at
FROM decisions d
JOIN experiments e ON e.id = d.experiment_id;

-- Backfill: spend_added
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'spend_added',
    'experiment',
    e.id,
    e.title,
    s.recorded_by,
    COALESCE(u.display_name, s.recorded_by),
    'Added spend of ' || s.amount || ' ' || s.currency || ' to ' || e.title,
    jsonb_build_object('amount', s.amount, 'currency', s.currency),
    s.created_at
FROM spend_records s
JOIN experiments e ON e.id = s.experiment_id
LEFT JOIN users u ON u.subject_id = s.recorded_by;

-- Backfill: artifact_added
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'artifact_added',
    'experiment',
    e.id,
    e.title,
    a.added_by,
    COALESCE(u.display_name, a.added_by),
    'Added artifact: ' || a.title || ' to ' || e.title,
    jsonb_build_object('artifact_title', a.title, 'artifact_type', a.artifact_type),
    a.created_at
FROM artifacts a
JOIN experiments e ON e.id = a.experiment_id
LEFT JOIN users u ON u.subject_id = a.added_by;

-- Backfill: idea_submitted
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'idea_submitted',
    'idea',
    i.id,
    i.title,
    i.submitter_id,
    COALESCE(u.display_name, i.submitter_id),
    'Submitted idea: ' || i.title,
    jsonb_build_object('category_id', i.category_id),
    i.created_at
FROM ideas i
LEFT JOIN users u ON u.subject_id = i.submitter_id;

-- Backfill: idea_stage_transition
INSERT INTO activity_events (id, event_type, entity_type, entity_id, entity_title, actor_id, actor_name, summary, metadata, created_at)
SELECT
    gen_random_uuid(),
    'idea_stage_transition',
    'idea',
    i.id,
    i.title,
    t.actor_id,
    t.actor_name,
    'Moved ' || i.title || ' from ' || t.from_stage || ' to ' || t.to_stage,
    jsonb_build_object('from_stage', t.from_stage, 'to_stage', t.to_stage),
    t.created_at
FROM idea_stage_transitions t
JOIN ideas i ON i.id = t.idea_id;
