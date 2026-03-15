-- V5: MVP Feature Items table

-- Add MVP-related history entry types
ALTER TYPE history_entry_type ADD VALUE IF NOT EXISTS 'mvp_item_added';
ALTER TYPE history_entry_type ADD VALUE IF NOT EXISTS 'mvp_item_completed';

-- Create mvp_feature_items table
CREATE TABLE mvp_feature_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    description TEXT,
    priority TEXT NOT NULL CHECK (priority IN ('must_have', 'should_have', 'nice_to_have')),
    acceptance_criteria TEXT,
    is_completed BOOLEAN NOT NULL DEFAULT FALSE,
    is_in_scope BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX mvp_items_experiment_sort_idx ON mvp_feature_items(experiment_id, sort_order);

CREATE TRIGGER mvp_feature_items_updated_at BEFORE UPDATE ON mvp_feature_items
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
