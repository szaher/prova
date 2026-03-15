# Research: Innovation Pipeline & Ideation System

**Feature**: 003-innovation-pipeline-ideation
**Date**: 2026-03-15

## R1: Text Similarity for Idea Duplicate Detection

**Decision**: Reuse the existing `pg_trgm` (trigram similarity) approach from experiment duplicate detection.

**Rationale**: The codebase already enables the `pg_trgm` extension in migration 001 and uses `similarity()` with a GIN index for experiment duplicate detection. The same pattern applies directly to ideas — concatenate `title || ' ' || problem_description` and compare with a 0.3 (30%) threshold per SC-007.

**Alternatives considered**:
- Full-text search (`tsvector`/`tsquery`): Better for keyword search, worse for fuzzy similarity matching. Does not produce a similarity score.
- Application-level similarity (Levenshtein, cosine): Requires loading all ideas into memory; does not scale. pg_trgm handles this at the database level with index support.
- Semantic similarity (embeddings): Overkill for MVP; adds external dependency. Can be added later if trigram matching proves insufficient.

**Implementation**: Add a GIN index `ideas_trgm_idx ON ideas USING GIN ((title || ' ' || problem_description) gin_trgm_ops)` in the ideas migration. Implement `FindSimilar()` on the IdeaStore using the same SQL pattern as `ExperimentStore.FindSimilar()`.

## R2: Vote Toggle Pattern with Unique Constraint

**Decision**: Use a `idea_votes` join table with a unique constraint on `(idea_id, voter_id)` and `INSERT ON CONFLICT DELETE` pattern for toggle behavior.

**Rationale**: A unique constraint at the database level guarantees one-vote-per-user-per-idea (FR-008). Toggle behavior (FR-009) maps naturally to an upsert/delete pattern. Denormalize `vote_count` on the `ideas` table for read performance (FR-010, SC-002), updated via trigger or application-level increment/decrement.

**Alternatives considered**:
- Application-level uniqueness check: Race conditions under concurrent requests. DB constraint is authoritative.
- Separate upvote/remove endpoints: Works but adds API surface. A single toggle endpoint is simpler (Lightweight by Default).
- No denormalized count (always COUNT): Slower list queries with 500+ ideas and 5000+ votes. Denormalized count with atomic update is preferred.

**Implementation**: Two-step in a transaction: (1) attempt INSERT into `idea_votes`; if conflict, DELETE the existing row and decrement count; if success, increment count. Return the new vote state (voted/unvoted) and updated count.

## R3: Idea-to-Experiment Linking on P1→P2 Transition

**Decision**: When an idea advances from P1 to P2 (FR-016), call the existing experiment creation service to create an experiment pre-populated with the idea's title, problem description, and submitter as owner. Store the resulting `experiment_id` on the idea record (FR-017). Roll back the stage transition if experiment creation fails (edge case).

**Rationale**: The experiment management system (features 001/002) is already operational. The idea simply needs to call `ExperimentService.Create()` with mapped fields. The bidirectional link is a nullable `experiment_id` FK on the ideas table.

**Alternatives considered**:
- Lazy linking (link later): Violates FR-016 which requires automatic experiment creation on transition.
- Embedding experiment fields in idea: Duplicates data and creates maintenance burden. A FK reference is cleaner.
- Event-driven async creation: Adds complexity; if experiment creation fails asynchronously, the user has no immediate feedback. Synchronous creation with rollback is simpler and matches the edge case requirement.

**Implementation**: In `IdeaService.AdvanceStage()`, when transitioning from P1 to P2, wrap in a transaction: (1) update idea stage, (2) create experiment via `ExperimentService`, (3) set `idea.experiment_id`, (4) record stage transition. If step 2 fails, return error and don't commit.

## R4: Pipeline Stage Reference Data

**Decision**: Model pipeline stages as Go constants (not a database table) since they are fixed (FR-012, assumption: "four pipeline stages are fixed and cannot be added/removed by users").

**Rationale**: With only 4 immutable stages, a database table adds unnecessary complexity. Constants with a stage metadata map (name, description, order, advisory criteria) are sufficient. The `pipeline_stage` column on ideas uses a PostgreSQL enum or varchar with a CHECK constraint.

**Alternatives considered**:
- Database reference table: Adds a join for every query, unnecessary for 4 fixed values.
- PostgreSQL ENUM type: Rigid to change but appropriate here since stages are fixed. Chosen approach.

**Implementation**: Define `PipelineStage` as a string enum in domain layer with values `p1_ideation`, `p2_hypothesis`, `p3_mvp`, `p4_productization`. Use a PostgreSQL `CREATE TYPE pipeline_stage AS ENUM (...)` in migration. Provide a `StageMetadata` map in the domain layer with name, description, order, and advisory entry criteria for display.

## R5: Idea Categories as Configurable Reference Data

**Decision**: Store categories in a `idea_categories` database table since they are admin-configurable (FR-028, FR-029).

**Rationale**: Unlike pipeline stages, categories can be added/renamed by admins. A database table with `name`, `display_order`, and `is_active` fields is the standard pattern. Seed the default set (cost reduction, revenue growth, customer experience, operational efficiency, compliance, research) in the migration.

**Implementation**: Create `idea_categories` table, seed defaults, FK from ideas to categories. Admin endpoints for add/rename. Use `is_active` flag instead of delete to preserve historical references.
