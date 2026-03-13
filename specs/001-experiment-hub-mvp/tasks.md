# Tasks: AI Experiment Hub MVP

**Input**: Design documents from `/specs/001-experiment-hub-mvp/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/

**Tests**: No test tasks generated (not explicitly requested in specification).

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Phase 1: Setup

**Purpose**: Project initialization and basic structure

- [x] T001 Initialize Go module and install dependencies (chi, pgx, golang-migrate, coreos/go-oidc, testify) in backend/go.mod
- [x] T002 [P] Create backend directory structure: backend/cmd/server/, backend/internal/{api,domain,service,store,webhook}/ per plan.md
- [x] T003 [P] Initialize React project with Vite, TypeScript, TanStack Query, and React Router in frontend/
- [x] T004 [P] Create deployment scaffold: deploy/Containerfile, deploy/kustomize/base/, deploy/kustomize/overlays/dev/, deploy/argocd/application.yaml

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T005 Create initial database migration with all tables (experiments, hypotheses, metrics, spend_records, artifacts, decisions, scores, score_weights, webhook_mappings, history_entries, user_roles) and indexes including pg_trgm extension in backend/internal/store/migrations/001_initial_schema.up.sql
- [x] T006 [P] Define all domain types and enums (Experiment, Hypothesis, Metric, SpendRecord, Artifact, Decision, Score, ScoreWeight, WebhookMapping, HistoryEntry, UserRole, status/transition enums) in backend/internal/domain/*.go
- [x] T007 [P] Implement OIDC authentication middleware (callback handler, JWT session cookie, /auth/me, /auth/logout) in backend/internal/api/middleware/auth.go
- [x] T008 [P] Implement RBAC authorization middleware with three-tier role checks (admin > editor > viewer) in backend/internal/api/middleware/rbac.go
- [x] T009 [P] Implement history entry store (create, list by experiment) in backend/internal/store/postgres/history.go
- [x] T010 [P] Implement history service (record changes for status, owner, decision, metric, spend, artifact, webhook, reopen events) in backend/internal/service/history.go
- [x] T011 Set up API router with auth/RBAC middleware chain, health check, and CORS in backend/internal/api/router.go
- [x] T012 Implement server entrypoint with database connection, migration runner, and graceful shutdown in backend/cmd/server/main.go
- [x] T013 [P] Create frontend API service layer with typed fetch wrapper and error handling in frontend/src/services/api.ts
- [x] T014 [P] Create frontend TypeScript types matching all backend domain entities in frontend/src/types/
- [x] T015 [P] Create frontend auth context with OIDC redirect flow, session check, and role-based route guards in frontend/src/hooks/useAuth.ts

**Checkpoint**: Foundation ready - user story implementation can now begin

---

## Phase 3: User Story 1 - Register a new AI experiment (Priority: P1)

**Goal**: A team lead can register a new AI experiment with required fields and see it in the shared portfolio. Duplicate experiments are detected before submission.

**Independent Test**: Create a new experiment record with title, problem statement, hypothesis, owner, baseline metric, and target metric. Confirm it appears in the system with a unique ID and proposed status. Submit a similar experiment and verify duplicate warning appears.

### Implementation for User Story 1

- [x] T016 [P] [US1] Implement experiment store (create, get by ID, update, list) in backend/internal/store/postgres/experiment.go
- [x] T017 [P] [US1] Implement hypothesis store (create, get by experiment ID, update) in backend/internal/store/postgres/hypothesis.go
- [x] T018 [P] [US1] Implement metric store (create, list by experiment, update) in backend/internal/store/postgres/metric.go
- [x] T019 [US1] Implement experiment service with status state machine validation (proposed > active > under_review > closed, paused transitions, reopen with rationale) in backend/internal/service/experiment.go
- [x] T020 [US1] Implement review-ready validation in experiment service: require title, problem_statement, hypothesis, owner, at least one metric with baseline and target before review_state can become ready_for_review (FR-002)
- [x] T021 [US1] Implement duplicate detection service using pg_trgm similarity on title + problem_statement with configurable threshold in backend/internal/service/duplicate.go
- [x] T022 [US1] Implement experiment API handlers: POST /api/v1/experiments (create with hypothesis + initial metrics, return 409 on duplicates), GET /api/v1/experiments/:id, PATCH /api/v1/experiments/:id (status transitions, field updates), GET /api/v1/experiments/:id/duplicates in backend/internal/api/handlers/experiment.go
- [x] T023 [US1] Implement experiment DTOs with request validation and response mapping in backend/internal/api/dto/experiment.go
- [x] T024 [P] [US1] Create ExperimentForm component with fields for title, problem statement, team, hypothesis (statement, success/failure criteria), intended review date, and initial metric (name, unit, baseline, target) in frontend/src/components/ExperimentForm/
- [x] T025 [P] [US1] Create DuplicateWarning component that displays similar experiments with similarity scores and allows confirm-or-link action in frontend/src/components/ExperimentForm/DuplicateWarning.tsx
- [x] T026 [US1] Create NewExperiment page integrating ExperimentForm with duplicate check on title/problem statement blur, form submission via API, and redirect to experiment detail on success in frontend/src/pages/NewExperiment.tsx

**Checkpoint**: At this point, experiments can be created with all required metadata, duplicates are detected, and review-ready validation enforces field completeness.

---

## Phase 4: User Story 2 - Compare experiments in one portfolio view (Priority: P1)

**Goal**: A leadership reviewer can view all AI experiments in one filterable, sortable table with KPI summary, and identify incomplete or stale experiments at a glance.

**Independent Test**: With multiple experiments in the system, open the portfolio view. Verify all experiments appear with title, owner, status, score, spend, and evidence completeness. Filter by team and status. Confirm incomplete and stale experiments are visually flagged.

### Implementation for User Story 2

- [x] T027 [US2] Implement portfolio service with aggregation queries: total experiments, active count, missing baseline count, missing owner count, total spend, decision breakdown, median cycle time, stale detection (30-day threshold), completeness flagging in backend/internal/service/portfolio.go
- [x] T028 [US2] Implement portfolio API handlers: GET /api/v1/experiments (list with filtering by team/owner/status/review_state, sorting, pagination, evidence_completeness and is_stale/is_incomplete computed fields), GET /api/v1/portfolio/summary (KPI aggregations) in backend/internal/api/handlers/portfolio.go
- [x] T029 [P] [US2] Create PortfolioTable component with sortable columns (title, owner, team, status, score, spend, decision), filter controls (team, owner, status, review state), pagination, and visual flags for incomplete/stale/missing-owner experiments in frontend/src/components/PortfolioTable/
- [x] T030 [P] [US2] Create DashboardKPIs component displaying total experiments, active experiments, missing baseline count, missing owner count, total spend, decision breakdown chart, and median cycle time in frontend/src/components/DashboardKPIs/
- [x] T031 [US2] Create Portfolio page integrating DashboardKPIs and PortfolioTable with URL-synced filter state and auto-refresh in frontend/src/pages/Portfolio.tsx

**Checkpoint**: At this point, leadership can view and filter the complete experiment portfolio with KPIs. Incomplete and stale experiments are clearly flagged.

---

## Phase 5: User Story 3 - Review evidence and record a decision (Priority: P2)

**Goal**: An experiment owner can update metrics and spend, attach evidence artifacts, and score an experiment. A reviewer can record a formal decision (Stop/Continue/Standardize/Productize) with rationale. Leadership can generate a monthly review summary.

**Independent Test**: Open an existing experiment, update a metric's current value, add a spend record, link an artifact, set a score, and record a decision with rationale. Verify all updates appear in the experiment detail and history. Generate the review export and verify it shows a one-page summary.

### Implementation for User Story 3

- [x] T032 [P] [US3] Implement spend record store (create, list by experiment, total by experiment) in backend/internal/store/postgres/spend.go
- [x] T033 [P] [US3] Implement artifact store (create, list by experiment, delete) in backend/internal/store/postgres/artifact.go
- [x] T034 [P] [US3] Implement decision store (create, list by experiment) in backend/internal/store/postgres/decision.go
- [x] T035 [P] [US3] Implement score store (upsert, get by experiment) and score weight store (get all, update) in backend/internal/store/postgres/score.go
- [x] T036 [US3] Implement scoring service with composite score calculation (weighted average formula), score weight management, and bulk recomputation on weight change in backend/internal/service/scoring.go
- [x] T037 [US3] Implement API handlers for metrics (POST /experiments/:id/metrics, PATCH /experiments/:id/metrics/:metric_id), spend (POST/GET /experiments/:id/spend), artifacts (POST/DELETE /experiments/:id/artifacts), decisions (POST/GET /experiments/:id/decisions), scoring (PUT /experiments/:id/score), and history (GET /experiments/:id/history) in backend/internal/api/handlers/
- [x] T038 [US3] Implement review export endpoint: GET /api/v1/portfolio/review-export with format=html (print-friendly one-page summary with KPIs, experiment table, decision log, flagged issues) and format=json in backend/internal/api/handlers/portfolio.go
- [x] T039 [US3] Implement admin endpoints: GET/PUT /api/v1/admin/users/:subject_id/role, GET/PUT /api/v1/admin/score-weights in backend/internal/api/handlers/admin.go
- [x] T040 [P] [US3] Create ExperimentDetail page showing experiment metadata, hypothesis, metrics table (baseline/current/target), spend history, artifacts list, score card, decision history, and audit log in frontend/src/pages/ExperimentDetail.tsx
- [x] T041 [P] [US3] Create DecisionPanel component with decision type selector (Stop/Continue/Standardize/Productize), rationale text area (required), submit button, and warning display when success criteria not met in frontend/src/components/DecisionPanel/
- [x] T042 [P] [US3] Create ScoreCard component with five dimension sliders (1-5), computed composite score display, and save action in frontend/src/components/ScoreCard/
- [x] T043 [US3] Create ReviewSummary page that fetches and displays the monthly review export (HTML rendered or JSON-to-component) with print button in frontend/src/pages/ReviewSummary.tsx

**Checkpoint**: At this point, the full experiment evidence lifecycle works: metrics, spend, artifacts, scoring, decisions, and review export.

---

## Phase 6: User Story 4 - Keep accountability current (Priority: P2)

**Goal**: A portfolio manager (Admin) can assign or reassign experiment ownership with full audit trail. Experiments without owners are flagged as at risk.

**Independent Test**: Assign an owner to an experiment, then change the owner. Verify the current owner is updated, the change appears in history, and the previous owner is recorded. Remove an owner and verify the experiment is flagged as at risk in the portfolio view.

### Implementation for User Story 4

- [x] T044 [US4] Implement owner reassignment logic in experiment service: validate Admin role for cross-user reassignment, record ownership change in history with previous and new owner, update experiment.owner_id and owner_name in backend/internal/service/experiment.go
- [x] T045 [US4] Add owner reassignment to PATCH /api/v1/experiments/:id handler: accept owner_id field (Admin only), trigger history entry with entry_type=owner_change in backend/internal/api/handlers/experiment.go
- [x] T046 [US4] Add missing-owner detection to portfolio service: flag experiments where owner is inactive or unresolvable, surface in portfolio summary KPIs in backend/internal/service/portfolio.go
- [x] T047 [US4] Add owner history timeline and reassignment UI (Admin-only owner picker) to ExperimentDetail page in frontend/src/pages/ExperimentDetail.tsx

**Checkpoint**: Ownership management is complete with audit trail. Ownerless experiments are flagged in the portfolio.

---

## Phase 7: Webhook Integration

**Purpose**: Inbound webhooks from GitHub and Jira for automatic experiment status and metric updates (FR-026 through FR-028)

- [x] T048 [P] Implement webhook mapping store (create, list by experiment, list by source, deactivate) in backend/internal/store/postgres/webhook.go
- [x] T049 Implement webhook service with HMAC signature verification, field mapping application, async in-process worker queue, and unmatched event logging in backend/internal/service/webhook.go
- [x] T050 [P] Implement GitHub webhook payload parser (extract repo, event type, PR/issue data) in backend/internal/webhook/github.go
- [x] T051 [P] Implement Jira webhook payload parser (extract project key, issue status, custom fields) in backend/internal/webhook/jira.go
- [x] T052 Implement webhook API handlers: POST /api/v1/webhooks/github, POST /api/v1/webhooks/jira (inbound endpoints with HMAC verification), and webhook mapping CRUD (POST/GET/DELETE /api/v1/experiments/:id/webhook-mappings) in backend/internal/api/handlers/webhook.go
- [x] T053 Add webhook mapping configuration UI to ExperimentDetail page: source type selector, source identifier input, field mapping builder, secret reference input in frontend/src/pages/ExperimentDetail.tsx

**Checkpoint**: GitHub and Jira webhooks can automatically update experiment status and metrics. All webhook-triggered changes are recorded in experiment history.

---

## Phase 8: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [x] T054 [P] Create multi-stage Containerfile: stage 1 builds Go binary, stage 2 builds frontend static assets, stage 3 produces final minimal image serving both in deploy/Containerfile
- [x] T055 [P] Create Kustomize base manifests (Deployment, Service, ConfigMap, Secret references, PostgreSQL connection) and dev overlay in deploy/kustomize/
- [x] T056 [P] Create Argo CD Application manifest pointing to kustomize overlay in deploy/argocd/application.yaml
- [x] T057 Add input sanitization for all text fields, CORS configuration, and request rate limiting middleware in backend/internal/api/middleware/
- [x] T058 Add print-friendly CSS for review export HTML output in backend/internal/api/handlers/ (embedded template)
- [x] T059 Run quickstart.md validation: verify local development setup, database setup, backend start, frontend start, and container build instructions are accurate

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Foundational completion
- **User Story 2 (Phase 4)**: Depends on Foundational completion. Can run in parallel with US1 if staffed, but benefits from US1 data for testing.
- **User Story 3 (Phase 5)**: Depends on Foundational completion. Independent of US1/US2 for implementation, but best tested with existing experiments.
- **User Story 4 (Phase 6)**: Depends on Foundational completion. Independent of US1-US3 for implementation, but owner reassignment requires existing experiments.
- **Webhooks (Phase 7)**: Depends on Foundational completion and experiment service from US1 (Phase 3). Can run in parallel with US2-US4.
- **Polish (Phase 8)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P1)**: Can start after Foundational (Phase 2) - Reads experiment data created by US1 but does not depend on US1 code
- **User Story 3 (P2)**: Can start after Foundational (Phase 2) - Adds spend/artifact/decision/score stores independently
- **User Story 4 (P2)**: Can start after Foundational (Phase 2) - Extends experiment service with owner reassignment

### Within Each User Story

- Store layer before service layer
- Service layer before API handlers
- API handlers before frontend components
- Pages integrate components last
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks T002-T004 can run in parallel
- All Foundational tasks marked [P] (T006-T010, T013-T015) can run in parallel
- Once Foundational completes, US1/US2/US3/US4 can start in parallel (if team capacity allows)
- Within US1: Store tasks T016-T018 can run in parallel; frontend T024-T025 can run in parallel
- Within US2: Frontend T029-T030 can run in parallel
- Within US3: Store tasks T032-T035 can run in parallel; frontend T040-T042 can run in parallel
- Within Phase 7 (Webhooks): T050-T051 can run in parallel
- All Polish tasks T054-T056 can run in parallel

---

## Implementation Strategy

### MVP First (User Story 1 + 2)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1 (experiment registration)
4. Complete Phase 4: User Story 2 (portfolio view)
5. **STOP and VALIDATE**: Create 3+ experiments, verify portfolio view with KPIs, filtering, and flagging
6. Deploy/demo if ready - this is the minimum viable portfolio

### Incremental Delivery

1. Complete Setup + Foundational -> Foundation ready
2. Add User Story 1 -> Create experiments -> Deploy/Demo
3. Add User Story 2 -> Portfolio view with KPIs -> Deploy/Demo (MVP!)
4. Add User Story 3 -> Evidence, decisions, review export -> Deploy/Demo
5. Add User Story 4 -> Owner management -> Deploy/Demo
6. Add Webhooks -> GitHub/Jira automation -> Deploy/Demo
7. Polish -> Container, Kustomize, Argo CD, security hardening -> Production-ready

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (experiment registration)
   - Developer B: User Story 2 (portfolio view)
3. After US1 + US2 complete (MVP):
   - Developer A: User Story 3 (decisions + evidence)
   - Developer B: User Story 4 (ownership) + Webhooks
4. Polish phase together

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- The history service (T010) is foundational because all stories depend on audit trail
- Webhook phase is separate because it cuts across US1/US3 but has its own store/service/handler stack
