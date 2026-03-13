-- AI Experiment Hub - Initial Schema
-- Requires PostgreSQL 16+ with pg_trgm extension

CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enum types
CREATE TYPE experiment_status AS ENUM ('proposed', 'active', 'paused', 'under_review', 'closed');
CREATE TYPE review_state AS ENUM ('draft', 'ready_for_review', 'reviewed');
CREATE TYPE artifact_type AS ENUM ('document', 'demo', 'repository', 'dashboard', 'report');
CREATE TYPE decision_type AS ENUM ('stop', 'continue', 'standardize', 'productize');
CREATE TYPE score_dimension AS ENUM ('impact', 'feasibility', 'evidence_strength', 'strategic_alignment', 'cost_efficiency');
CREATE TYPE webhook_source_type AS ENUM ('github', 'jira');
CREATE TYPE history_entry_type AS ENUM ('status_change', 'owner_change', 'decision', 'metric_update', 'spend_added', 'artifact_added', 'webhook_update', 'reopen');
CREATE TYPE user_role AS ENUM ('admin', 'editor', 'viewer');

-- Experiments
CREATE TABLE experiments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title TEXT NOT NULL CHECK (char_length(title) <= 255),
    problem_statement TEXT NOT NULL,
    team TEXT NOT NULL,
    owner_id TEXT NOT NULL,
    owner_name TEXT NOT NULL,
    status experiment_status NOT NULL DEFAULT 'proposed',
    review_state review_state NOT NULL DEFAULT 'draft',
    intended_review_date DATE NOT NULL DEFAULT (CURRENT_DATE + INTERVAL '30 days'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ
);

CREATE INDEX experiments_owner_id_idx ON experiments(owner_id);
CREATE INDEX experiments_status_idx ON experiments(status);
CREATE INDEX experiments_team_idx ON experiments(team);
CREATE INDEX experiments_updated_at_idx ON experiments(updated_at);
CREATE INDEX experiments_trgm_idx ON experiments USING GIN ((title || ' ' || problem_statement) gin_trgm_ops);

-- Hypotheses (1:1 with experiment)
CREATE TABLE hypotheses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL UNIQUE REFERENCES experiments(id) ON DELETE CASCADE,
    statement TEXT NOT NULL,
    success_criteria TEXT NOT NULL,
    failure_criteria TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Metrics (1:N with experiment)
CREATE TABLE metrics (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    unit TEXT NOT NULL,
    baseline_value NUMERIC,
    target_value NUMERIC,
    current_value NUMERIC,
    measurement_description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX metrics_experiment_id_idx ON metrics(experiment_id);

-- Spend records (1:N with experiment)
CREATE TABLE spend_records (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    amount NUMERIC(12,2) NOT NULL,
    currency TEXT NOT NULL DEFAULT 'USD',
    description TEXT,
    recorded_date DATE NOT NULL,
    recorded_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX spend_experiment_id_idx ON spend_records(experiment_id);

-- Artifacts (1:N with experiment)
CREATE TABLE artifacts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    artifact_type artifact_type NOT NULL,
    url TEXT NOT NULL,
    added_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Decisions (1:N with experiment)
CREATE TABLE decisions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    decision_type decision_type NOT NULL,
    rationale TEXT NOT NULL CHECK (char_length(rationale) > 0),
    reviewer_id TEXT NOT NULL,
    reviewer_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX decisions_experiment_id_idx ON decisions(experiment_id);

-- Scores (1:1 with experiment)
CREATE TABLE scores (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL UNIQUE REFERENCES experiments(id) ON DELETE CASCADE,
    impact SMALLINT NOT NULL CHECK (impact BETWEEN 1 AND 5),
    feasibility SMALLINT NOT NULL CHECK (feasibility BETWEEN 1 AND 5),
    evidence_strength SMALLINT NOT NULL CHECK (evidence_strength BETWEEN 1 AND 5),
    strategic_alignment SMALLINT NOT NULL CHECK (strategic_alignment BETWEEN 1 AND 5),
    cost_efficiency SMALLINT NOT NULL CHECK (cost_efficiency BETWEEN 1 AND 5),
    composite_score NUMERIC(4,2) NOT NULL,
    scored_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Score weights (admin-configurable)
CREATE TABLE score_weights (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dimension score_dimension NOT NULL UNIQUE,
    weight NUMERIC(3,2) NOT NULL CHECK (weight > 0) DEFAULT 1.00,
    updated_by TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Seed default equal weights
INSERT INTO score_weights (dimension, weight, updated_by) VALUES
    ('impact', 1.00, 'system'),
    ('feasibility', 1.00, 'system'),
    ('evidence_strength', 1.00, 'system'),
    ('strategic_alignment', 1.00, 'system'),
    ('cost_efficiency', 1.00, 'system');

-- Webhook mappings (1:N with experiment)
CREATE TABLE webhook_mappings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    source_type webhook_source_type NOT NULL,
    source_identifier TEXT NOT NULL,
    field_mappings JSONB NOT NULL,
    secret_ref TEXT NOT NULL,
    created_by TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX webhook_mappings_source_idx ON webhook_mappings(source_type, source_identifier);

-- History entries (1:N with experiment)
CREATE TABLE history_entries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    entry_type history_entry_type NOT NULL,
    previous_value JSONB,
    new_value JSONB NOT NULL,
    changed_by TEXT NOT NULL,
    rationale TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX history_experiment_id_idx ON history_entries(experiment_id);

-- User roles
CREATE TABLE user_roles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    subject_id TEXT NOT NULL UNIQUE,
    display_name TEXT NOT NULL,
    role user_role NOT NULL DEFAULT 'viewer',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Updated_at trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER experiments_updated_at BEFORE UPDATE ON experiments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER hypotheses_updated_at BEFORE UPDATE ON hypotheses FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER metrics_updated_at BEFORE UPDATE ON metrics FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER scores_updated_at BEFORE UPDATE ON scores FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER score_weights_updated_at BEFORE UPDATE ON score_weights FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER webhook_mappings_updated_at BEFORE UPDATE ON webhook_mappings FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER user_roles_updated_at BEFORE UPDATE ON user_roles FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
