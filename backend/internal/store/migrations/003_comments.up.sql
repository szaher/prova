-- V3: Comments table for experiment discussions

-- Add comment-related history entry types
ALTER TYPE history_entry_type ADD VALUE IF NOT EXISTS 'comment';
ALTER TYPE history_entry_type ADD VALUE IF NOT EXISTS 'comment_reply';

-- Create comments table
CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    author_id TEXT NOT NULL,
    parent_id UUID REFERENCES comments(id),
    content TEXT NOT NULL CHECK (char_length(content) <= 5000),
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX comments_experiment_created_idx ON comments(experiment_id, created_at);
CREATE INDEX comments_parent_id_idx ON comments(parent_id);

CREATE TRIGGER comments_updated_at BEFORE UPDATE ON comments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
