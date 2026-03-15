-- V7: Innovation Pipeline & Ideation System

-- Pipeline stage enum
CREATE TYPE pipeline_stage AS ENUM (
    'p1_ideation',
    'p2_hypothesis',
    'p3_mvp',
    'p4_productization'
);

-- Idea status enum
CREATE TYPE idea_status AS ENUM (
    'submitted',
    'in_progress',
    'archived'
);

-- Idea categories (configurable by admins)
CREATE TABLE idea_categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    display_order INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER idea_categories_updated_at BEFORE UPDATE ON idea_categories
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Seed default categories (FR-028)
INSERT INTO idea_categories (name, display_order) VALUES
    ('Cost Reduction', 1),
    ('Revenue Growth', 2),
    ('Customer Experience', 3),
    ('Operational Efficiency', 4),
    ('Compliance', 5),
    ('Research', 6);

-- Ideas table
CREATE TABLE ideas (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL CHECK (char_length(title) <= 255),
    problem_description TEXT NOT NULL,
    proposed_approach TEXT,
    expected_impact TEXT,
    category_id UUID NOT NULL REFERENCES idea_categories(id),
    pipeline_stage pipeline_stage NOT NULL DEFAULT 'p1_ideation',
    status idea_status NOT NULL DEFAULT 'submitted',
    submitter_id TEXT NOT NULL,
    vote_count INTEGER NOT NULL DEFAULT 0,
    experiment_id UUID REFERENCES experiments(id),
    is_leadership_sponsored BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    archived_at TIMESTAMPTZ
);

CREATE INDEX ideas_category_idx ON ideas(category_id);
CREATE INDEX ideas_pipeline_stage_idx ON ideas(pipeline_stage);
CREATE INDEX ideas_status_idx ON ideas(status);
CREATE INDEX ideas_submitter_idx ON ideas(submitter_id);
CREATE INDEX ideas_vote_count_idx ON ideas(vote_count DESC);
CREATE INDEX ideas_created_at_idx ON ideas(created_at DESC);
CREATE INDEX ideas_trgm_idx ON ideas USING GIN ((title || ' ' || problem_description) gin_trgm_ops);

CREATE TRIGGER ideas_updated_at BEFORE UPDATE ON ideas
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Idea votes (one per user per idea)
CREATE TABLE idea_votes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idea_id UUID NOT NULL REFERENCES ideas(id) ON DELETE CASCADE,
    voter_id TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (idea_id, voter_id)
);

CREATE INDEX idea_votes_idea_idx ON idea_votes(idea_id);
CREATE INDEX idea_votes_voter_idx ON idea_votes(voter_id);

-- Idea stage transitions (audit trail)
CREATE TABLE idea_stage_transitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idea_id UUID NOT NULL REFERENCES ideas(id) ON DELETE CASCADE,
    from_stage pipeline_stage NOT NULL,
    to_stage pipeline_stage NOT NULL,
    rationale TEXT NOT NULL,
    actor_id TEXT NOT NULL,
    actor_name TEXT NOT NULL,
    is_fast_track BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idea_stage_transitions_idea_idx ON idea_stage_transitions(idea_id, created_at DESC);

-- Idea comments (threaded, one level nesting)
CREATE TABLE idea_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idea_id UUID NOT NULL REFERENCES ideas(id) ON DELETE CASCADE,
    author_id TEXT NOT NULL,
    parent_id UUID REFERENCES idea_comments(id),
    content TEXT NOT NULL CHECK (char_length(content) <= 5000),
    is_deleted BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idea_comments_idea_created_idx ON idea_comments(idea_id, created_at);
CREATE INDEX idea_comments_parent_idx ON idea_comments(parent_id);

CREATE TRIGGER idea_comments_updated_at BEFORE UPDATE ON idea_comments
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
