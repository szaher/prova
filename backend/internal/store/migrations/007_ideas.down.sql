-- V7 rollback: Drop ideas tables and enums

DROP TABLE IF EXISTS idea_comments;
DROP TABLE IF EXISTS idea_stage_transitions;
DROP TABLE IF EXISTS idea_votes;
DROP TABLE IF EXISTS ideas;
DROP TABLE IF EXISTS idea_categories;
DROP TYPE IF EXISTS idea_status;
DROP TYPE IF EXISTS pipeline_stage;
