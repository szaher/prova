-- Business Analysis Tables for AI Experiment Hub
-- Phase 8 (US6) - Market, GTM, ROI, Competitive, and Risk Analysis

-- Add new history entry type for business analysis updates
ALTER TYPE history_entry_type ADD VALUE IF NOT EXISTS 'business_analysis_updated';

-- Market Analysis (1:1 with experiment) - TAM/SAM/SOM market sizing
CREATE TABLE market_analyses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL UNIQUE REFERENCES experiments(id) ON DELETE CASCADE,
    tam_value NUMERIC(15,2),
    tam_source TEXT,
    tam_confidence TEXT,
    sam_value NUMERIC(15,2),
    sam_source TEXT,
    sam_confidence TEXT,
    som_value NUMERIC(15,2),
    som_source TEXT,
    som_confidence TEXT,
    currency TEXT NOT NULL DEFAULT 'USD',
    assessed_at DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER market_analyses_updated_at BEFORE UPDATE ON market_analyses
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Go-To-Market Strategy (1:1 with experiment)
CREATE TABLE gtm_strategies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL UNIQUE REFERENCES experiments(id) ON DELETE CASCADE,
    target_audience TEXT,
    value_proposition TEXT,
    channels TEXT[],
    pricing_model TEXT,
    key_partnerships TEXT[],
    launch_timeline_start DATE,
    launch_timeline_end DATE,
    readiness_level TEXT NOT NULL DEFAULT 'draft',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER gtm_strategies_updated_at BEFORE UPDATE ON gtm_strategies
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ROI Projections (1:1 with experiment)
CREATE TABLE roi_projections (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL UNIQUE REFERENCES experiments(id) ON DELETE CASCADE,
    costs JSONB NOT NULL DEFAULT '[]',
    benefits JSONB NOT NULL DEFAULT '[]',
    payback_period_months INTEGER,
    discount_rate NUMERIC(5,4),
    npv NUMERIC(15,2),
    currency TEXT NOT NULL DEFAULT 'USD',
    projection_date DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX roi_projections_npv_idx ON roi_projections(npv);

CREATE TRIGGER roi_projections_updated_at BEFORE UPDATE ON roi_projections
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Competitive Analysis Entries (1:N with experiment)
CREATE TABLE competitive_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    competitor_name TEXT NOT NULL,
    description TEXT,
    feature_scores JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX competitive_entries_experiment_idx ON competitive_entries(experiment_id);

CREATE TRIGGER competitive_entries_updated_at BEFORE UPDATE ON competitive_entries
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Risk Entries (1:N with experiment)
CREATE TABLE risk_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    category TEXT NOT NULL CHECK (category IN ('technical', 'market', 'regulatory', 'operational')),
    description TEXT NOT NULL,
    likelihood INTEGER NOT NULL CHECK (likelihood BETWEEN 1 AND 5),
    impact INTEGER NOT NULL CHECK (impact BETWEEN 1 AND 5),
    risk_score INTEGER NOT NULL GENERATED ALWAYS AS (likelihood * impact) STORED,
    mitigation TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX risk_entries_experiment_idx ON risk_entries(experiment_id);
CREATE INDEX risk_entries_risk_score_idx ON risk_entries(risk_score);

CREATE TRIGGER risk_entries_updated_at BEFORE UPDATE ON risk_entries
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
