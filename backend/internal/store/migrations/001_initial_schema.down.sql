DROP TRIGGER IF EXISTS user_roles_updated_at ON user_roles;
DROP TRIGGER IF EXISTS webhook_mappings_updated_at ON webhook_mappings;
DROP TRIGGER IF EXISTS score_weights_updated_at ON score_weights;
DROP TRIGGER IF EXISTS scores_updated_at ON scores;
DROP TRIGGER IF EXISTS metrics_updated_at ON metrics;
DROP TRIGGER IF EXISTS hypotheses_updated_at ON hypotheses;
DROP TRIGGER IF EXISTS experiments_updated_at ON experiments;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS history_entries;
DROP TABLE IF EXISTS webhook_mappings;
DROP TABLE IF EXISTS score_weights;
DROP TABLE IF EXISTS scores;
DROP TABLE IF EXISTS decisions;
DROP TABLE IF EXISTS artifacts;
DROP TABLE IF EXISTS spend_records;
DROP TABLE IF EXISTS metrics;
DROP TABLE IF EXISTS hypotheses;
DROP TABLE IF EXISTS experiments;

DROP TYPE IF EXISTS user_role;
DROP TYPE IF EXISTS history_entry_type;
DROP TYPE IF EXISTS webhook_source_type;
DROP TYPE IF EXISTS score_dimension;
DROP TYPE IF EXISTS decision_type;
DROP TYPE IF EXISTS artifact_type;
DROP TYPE IF EXISTS review_state;
DROP TYPE IF EXISTS experiment_status;

DROP EXTENSION IF EXISTS "uuid-ossp";
DROP EXTENSION IF EXISTS "pg_trgm";
