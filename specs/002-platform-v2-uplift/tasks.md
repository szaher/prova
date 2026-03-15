# Tasks: Platform V2 Uplift

**Input**: Design documents from `/specs/002-platform-v2-uplift/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Included per spec FR-041 and research R7. Backend service-layer tests are required; frontend tests are deferred.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization, dependency updates, and documentation

- [x] T001 Create README.md at repository root with architecture overview, local dev setup, environment configuration, and contribution workflow
- [x] T002 [P] Add Ant Design 5.x dependencies (`antd`, `@ant-design/icons`) to frontend/package.json
- [x] T003 [P] Add backend dependencies: `slack-go/slack`, `testify` to backend/go.mod
- [x] T004 [P] Create Ant Design theme configuration in frontend/src/theme/antd-theme.ts

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**CRITICAL**: No user story work can begin until this phase is complete

- [x] T005 Create migration 002_users_table (up + down) in backend/internal/store/migrations/
- [x] T006 Define User domain entity with all fields in backend/internal/domain/user.go
- [x] T007 Implement PostgreSQL user store (Upsert, GetBySubjectID, List, UpdateRole, UpdateActive, Search) in backend/internal/store/postgres/user.go
- [x] T008 Implement user service (auto-register, role update, search, deactivation) in backend/internal/service/user.go
- [x] T009 Update auth middleware to auto-register users via user store upsert in backend/internal/api/middleware/auth.go
- [x] T010 Update dev auth middleware to upsert dev user into user store in backend/internal/api/middleware/devauth.go
- [x] T011 Create test database helper utilities in backend/internal/test/testdb.go
- [x] T012 Wire user store and service in backend/cmd/server/main.go and pass to admin handler

**Checkpoint**: Foundation ready - user store operational, auth middleware auto-registers users

---

## Phase 3: User Story 1 - Manage users and roles reliably (Priority: P1)

**Goal**: Administrators can view, search, and manage all registered users and their roles. The nil pointer crash on UpdateUserRole is fixed.

**Independent Test**: An admin opens user management, sees all users, changes a role, and confirms persistence after refresh.

### Tests for User Story 1

- [x] T013 [P] [US1] Write user service tests (upsert, role update, search, deactivation) in backend/internal/service/user_test.go
- [X] T014 [P] [US1] Write user store tests (CRUD, search, edge cases) in backend/internal/store/postgres/user_test.go

### Implementation for User Story 1

- [x] T015 [US1] Create user DTOs (list response, role update request, active update request) in backend/internal/api/dto/user.go
- [x] T016 [US1] Rewrite admin handler with real user store: ListUsers (with search/filter), UpdateUserRole (fix nil pointer), UpdateUserActive in backend/internal/api/handlers/admin.go
- [x] T017 [US1] Add admin routes for PUT /admin/users/{subjectID}/role and PUT /admin/users/{subjectID}/active in backend/internal/api/router.go
- [x] T018 [US1] Add User type definitions to frontend/src/types/index.ts
- [x] T019 [US1] Add user API service methods (listUsers, updateRole, updateActive) to frontend/src/services/api.ts
- [x] T020 [US1] Create UserManagement component (user table with search, role editor, active toggle) in frontend/src/components/UserManagement/
- [x] T021 [US1] Create AdminUsers page wiring UserManagement component in frontend/src/pages/AdminUsers.tsx
- [x] T022 [US1] Update navigation to link to admin user management in frontend/src/components/NavBar/

**Checkpoint**: User management fully functional. Admins can list, search, and manage users and roles without errors.

---

## Phase 4: User Story 2 - Experience a modern, rich interface (Priority: P1)

**Goal**: All existing pages migrated to Ant Design with consistent theming, responsive layouts, loading states, and polished interactions.

**Independent Test**: Navigate all primary screens and verify consistent design, responsive behavior, loading states, and visual feedback.

### Implementation for User Story 2

- [x] T023 [US2] Migrate NavBar to Ant Design Layout.Header + Menu in frontend/src/components/NavBar/
- [x] T024 [P] [US2] Migrate DashboardKPIs to Ant Design Statistic cards in frontend/src/components/DashboardKPIs/
- [x] T025 [P] [US2] Migrate PortfolioTable to Ant Design Table with built-in sort/filter/pagination in frontend/src/components/PortfolioTable/
- [x] T026 [P] [US2] Migrate ScoreCard to Ant Design Card + Progress in frontend/src/components/ScoreCard/
- [x] T027 [P] [US2] Migrate DecisionPanel to Ant Design Card + Form in frontend/src/components/DecisionPanel/
- [x] T028 [US2] Migrate Portfolio page to Ant Design layout with skeleton loading in frontend/src/pages/Portfolio.tsx
- [x] T029 [US2] Migrate ExperimentDetail page to Ant Design Collapse sections, Tabs, and skeleton loading in frontend/src/pages/ExperimentDetail.tsx
- [x] T030 [US2] Migrate NewExperiment page to Ant Design Form with validation feedback in frontend/src/pages/NewExperiment.tsx
- [x] T031 [US2] Migrate ReviewSummary page to Ant Design layout in frontend/src/pages/ReviewSummary.tsx
- [x] T032 [US2] Migrate ExperimentForm to Ant Design Form components in frontend/src/components/ExperimentForm/
- [x] T033 [US2] Add global notification (toast) system using Ant Design notification API in frontend/src/App.tsx
- [x] T034 [US2] Add responsive breakpoints and test all pages at 768px, 1280px, and 2560px widths

**Checkpoint**: All pages use Ant Design with consistent theme, loading states, and responsive behavior.

---

## Phase 5: User Story 3 - Track experiment activity and collaborate with comments (Priority: P2)

**Goal**: Unified activity feed showing system events and user comments with threading, filtering, and pagination.

**Independent Test**: View activity feed, add a comment, reply to it, filter by type, and verify audit trail.

### Tests for User Story 3

- [X] T035 [P] [US3] Write comment service tests (create, reply, list with pagination, soft-delete) in backend/internal/service/comment_test.go
- [X] T036 [P] [US3] Write comment store tests (CRUD, threading, pagination) in backend/internal/store/postgres/comment_test.go

### Implementation for User Story 3

- [x] T037 [US3] Create migration 003_comments (up + down) in backend/internal/store/migrations/
- [x] T038 [P] [US3] Define Comment domain entity in backend/internal/domain/comment.go
- [x] T039 [US3] Implement PostgreSQL comment store (Create, GetByExperiment with pagination, SoftDelete) in backend/internal/store/postgres/comment.go
- [x] T040 [US3] Implement comment service (create with history integration, reply, list, soft-delete with audit) in backend/internal/service/comment.go
- [x] T041 [P] [US3] Create comment DTOs (create request, list response with pagination) in backend/internal/api/dto/comment.go
- [x] T042 [US3] Create comment handler (POST, GET with pagination, DELETE soft) in backend/internal/api/handlers/comment.go
- [x] T043 [US3] Register comment routes (POST/GET /experiments/{id}/comments, DELETE /experiments/{id}/comments/{commentID}) in backend/internal/api/router.go
- [x] T044 [US3] Wire comment store, service, and handler in backend/cmd/server/main.go
- [x] T045 [P] [US3] Add Comment types and API methods to frontend/src/types/index.ts and frontend/src/services/api.ts
- [x] T046 [US3] Create ActivityFeed component (unified timeline with system events + comments, filtering by type) in frontend/src/components/ActivityFeed/
- [x] T047 [US3] Create CommentBox component (input with threading, character count, submit) in frontend/src/components/CommentBox/
- [x] T048 [US3] Integrate ActivityFeed and CommentBox into ExperimentDetail page in frontend/src/pages/ExperimentDetail.tsx

**Checkpoint**: Comments and activity feed functional. Users can comment, reply, filter, and paginate.

---

## Phase 6: User Story 4 - Receive proactive notifications via Slack and email (Priority: P2)

**Goal**: Async notification delivery via Slack and email for experiment lifecycle events, with user preference management and weekly digest.

**Independent Test**: Configure notifications, trigger a status change, and verify Slack message and email arrive within 5 minutes.

### Tests for User Story 4

- [x] T049 [P] [US4] Write notification service tests (preference matching, event routing, digest building) in backend/internal/service/notification_test.go

### Implementation for User Story 4

- [x] T050 [US4] Create migration 004_notifications (up + down: notification_preferences, notification_logs tables) in backend/internal/store/migrations/
- [x] T051 [P] [US4] Define NotificationPreference, NotificationLog, NotificationEvent domain entities in backend/internal/domain/notification.go
- [x] T052 [US4] Implement PostgreSQL notification store (preference CRUD, log insert/update, retry query) in backend/internal/store/postgres/notification.go
- [x] T053 [US4] Implement Slack message sender (Block Kit formatting, channel posting) in backend/internal/service/slack.go
- [x] T054 [P] [US4] Implement email sender (SMTP with html/template, event notification template, digest template) in backend/internal/service/email.go
- [x] T055 [US4] Implement notification dispatcher service (preference matching, multi-channel routing, retry with exponential backoff) in backend/internal/service/notification.go
- [x] T056 [US4] Implement async notification worker (buffered channel, sequential processing, graceful shutdown) in backend/internal/worker/notification.go
- [x] T057 [US4] Implement weekly digest scheduler, stale experiment detection, and reminder sending in backend/internal/worker/digest.go
- [x] T058 [P] [US4] Create notification DTOs (preference request/response, admin config) in backend/internal/api/dto/notification.go
- [x] T059 [US4] Create notification handler (GET/PUT preferences, GET/PUT admin config) in backend/internal/api/handlers/notification.go
- [x] T060 [US4] Register notification routes (/notifications/preferences, /admin/notifications/config) in backend/internal/api/router.go
- [x] T061 [US4] Wire notification store, services, worker, and digest scheduler in backend/cmd/server/main.go
- [x] T062 [US4] Integrate notification events into existing experiment service (status change, decision, ownership change, metric update) in backend/internal/service/experiment.go
- [x] T063 [US4] Integrate notification events into comment service (new comment) in backend/internal/service/comment.go
- [x] T064 [P] [US4] Add notification preference types and API methods to frontend/src/types/index.ts and frontend/src/services/api.ts
- [x] T065 [US4] Create NotificationPrefs component (channel x event_type toggle grid) in frontend/src/components/NotificationPrefs/
- [x] T066 [US4] Create NotificationSettings page wiring preferences and admin config in frontend/src/pages/NotificationSettings.tsx
- [x] T067 [US4] Add notification settings link to navigation in frontend/src/components/NavBar/
- [x] T068 [US4] Update docker-compose.yaml and .env.example with Slack and SMTP environment variables in deploy/docker-compose/

**Checkpoint**: Notifications delivered async via Slack and email. Users can manage preferences. Weekly digest operational.

---

## Phase 7: User Story 5 - Define an MVP scope for each experiment (Priority: P3)

**Goal**: Experiment owners can define MVP feature items with priorities, track completion, and surface MVP status in the portfolio.

**Independent Test**: Add MVP items to an experiment, mark some complete, verify completion percentage, and check portfolio indicator.

### Implementation for User Story 5

- [x] T069 [US5] Create migration 005_mvp_items (up + down) in backend/internal/store/migrations/
- [x] T070 [P] [US5] Define MVPFeatureItem domain entity in backend/internal/domain/mvp.go
- [x] T071 [US5] Implement PostgreSQL MVP item store (Create, List with summary, Update, Delete) in backend/internal/store/postgres/mvp.go
- [x] T072 [US5] Implement MVP service (CRUD, completion percentage calculation, history integration) in backend/internal/service/mvp.go
- [x] T073 [P] [US5] Create MVP DTOs (item request/response, list with summary) in backend/internal/api/dto/mvp.go
- [x] T074 [US5] Create MVP handler (POST/GET items, PATCH/DELETE items/{itemID}) in backend/internal/api/handlers/mvp.go
- [x] T075 [US5] Register MVP routes (/experiments/{id}/mvp/items, /experiments/{id}/mvp/items/{itemID}) in backend/internal/api/router.go
- [x] T076 [US5] Wire MVP store, service, and handler in backend/cmd/server/main.go
- [x] T077 [P] [US5] Add MVPFeatureItem types and API methods to frontend/src/types/index.ts and frontend/src/services/api.ts
- [x] T078 [US5] Create MVPDefinition component (item list, priority tags, completion checkboxes, progress bar, out-of-scope section) in frontend/src/components/MVPDefinition/
- [x] T079 [US5] Integrate MVPDefinition into ExperimentDetail page as a collapsible section in frontend/src/pages/ExperimentDetail.tsx
- [x] T080 [US5] Add MVP completion indicator column to portfolio table in frontend/src/components/PortfolioTable/

**Checkpoint**: MVP definition fully functional. Owners define scope, track progress, portfolio shows completion.

---

## Phase 8: User Story 6 - Analyze business viability with strategic frameworks (Priority: P3)

**Goal**: Structured business analysis sections (market analysis, GTM, ROI, competitive, risk) with portfolio-level sorting and filtering.

**Independent Test**: Fill market analysis, GTM, ROI, add competitors and risks, verify portfolio sorting by ROI and market size.

### Implementation for User Story 6

- [x] T081 [US6] Create migration 006_business_analysis (up + down: market_analyses, gtm_strategies, roi_projections, competitive_entries, risk_entries tables) in backend/internal/store/migrations/
- [x] T082 [P] [US6] Define MarketAnalysis domain entity in backend/internal/domain/market_analysis.go
- [x] T083 [P] [US6] Define GTMStrategy domain entity in backend/internal/domain/gtm_strategy.go
- [x] T084 [P] [US6] Define ROIProjection domain entity in backend/internal/domain/roi_projection.go
- [x] T085 [P] [US6] Define CompetitiveEntry domain entity in backend/internal/domain/competitive.go
- [x] T086 [P] [US6] Define RiskEntry domain entity in backend/internal/domain/risk.go
- [x] T087 [P] [US6] Implement PostgreSQL market analysis store (Upsert, Get by experiment) in backend/internal/store/postgres/market.go
- [x] T088 [P] [US6] Implement PostgreSQL GTM strategy store (Upsert, Get by experiment) in backend/internal/store/postgres/gtm.go
- [x] T089 [P] [US6] Implement PostgreSQL ROI projection store (Upsert, Get by experiment) in backend/internal/store/postgres/roi.go
- [x] T090 [P] [US6] Implement PostgreSQL competitive entry store (Create, List, Update, Delete) in backend/internal/store/postgres/competitive.go
- [x] T091 [P] [US6] Implement PostgreSQL risk entry store (Create, List, Update, Delete) in backend/internal/store/postgres/risk.go
- [x] T092 [US6] Implement business analysis aggregation service (portfolio sorting/filtering by ROI, TAM, GTM readiness) in backend/internal/service/business.go
- [x] T093 [P] [US6] Create business analysis DTOs (market, GTM, ROI, competitive, risk request/response) in backend/internal/api/dto/business.go
- [x] T094 [US6] Create business analysis handler (all GET/PUT/POST/PATCH/DELETE endpoints per contracts) in backend/internal/api/handlers/business.go
- [x] T095 [US6] Register business analysis routes (/experiments/{id}/business/*) in backend/internal/api/router.go
- [x] T096 [US6] Wire all business analysis stores, service, and handler in backend/cmd/server/main.go
- [x] T097 [P] [US6] Add all business analysis types and API methods to frontend/src/types/index.ts and frontend/src/services/api.ts
- [x] T098 [P] [US6] Create MarketAnalysis component (TAM/SAM/SOM form with currency, source, confidence) in frontend/src/components/MarketAnalysis/
- [x] T099 [P] [US6] Create GTMCanvas component (structured form with channels array, partnerships array, timeline) in frontend/src/components/GTMCanvas/
- [x] T100 [P] [US6] Create ROIProjection component (cost/benefit tables, payback period, NPV calculator) in frontend/src/components/ROIProjection/
- [x] T101 [P] [US6] Create CompetitiveMatrix component (competitor list, feature score grid) in frontend/src/components/CompetitiveMatrix/
- [x] T102 [P] [US6] Create RiskMatrix component (likelihood x impact grid, risk score display, mitigation) in frontend/src/components/RiskMatrix/
- [x] T103 [US6] Integrate all business analysis components into ExperimentDetail page as a tabbed section in frontend/src/pages/ExperimentDetail.tsx
- [x] T104 [US6] Add portfolio sorting/filtering by ROI, TAM, GTM readiness to PortfolioTable in frontend/src/components/PortfolioTable/

**Checkpoint**: Business analysis sections functional. Portfolio supports sorting by ROI and market size.

---

## Phase 9: Polish & Cross-Cutting Concerns

**Purpose**: Testing, quality, and cross-cutting improvements

- [x] T105 Verify audit/history logging for comments, MVP item changes, and business analysis updates across all new services
- [x] T106 Update DashboardKPIs to include new indicators: experiments with MVP definition, experiments with business analysis, MVP completion rates in frontend/src/components/DashboardKPIs/
- [x] T107 Create admin settings endpoint (GET/PUT /admin/settings for base_currency, stale_threshold_days) in backend/internal/api/handlers/admin.go and register route in backend/internal/api/router.go
- [x] T108 Write experiment service tests (status state machine transitions, valid/invalid) in backend/internal/service/experiment_test.go
- [x] T109 [P] Write scoring service tests (composite score calculation, weight updates) in backend/internal/service/scoring_test.go
- [x] T110 [P] Write duplicate detection service tests (similarity threshold, edge cases) in backend/internal/service/duplicate_test.go
- [x] T111 Update docker-compose.yaml with new migration references and verify full-stack docker build in deploy/docker-compose/
- [x] T112 [P] Update .env.example with all new environment variables (Slack, SMTP, digest) in deploy/docker-compose/
- [X] T113 Run quickstart.md validation: verify all local dev setup steps, test scenarios, and docker-compose full stack
- [x] T114 Verify null-safety across all new list endpoints (ensure nil slices serialize as [] not null)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **US1 (Phase 3)**: Depends on Foundational - user store must exist
- **US2 (Phase 4)**: Depends on Setup (Ant Design deps) - can run in parallel with US1
- **US3 (Phase 5)**: Depends on Foundational (user store for comment authors)
- **US4 (Phase 6)**: Depends on Foundational (user store for preferences) and US3 (comment notifications)
- **US5 (Phase 7)**: Depends on Foundational only - independent of US1-US4
- **US6 (Phase 8)**: Depends on Foundational only - independent of US1-US5
- **Polish (Phase 9)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (P1)**: Foundational only. No cross-story dependencies.
- **US2 (P1)**: Setup only (Ant Design). Can run in parallel with all stories.
- **US3 (P2)**: Foundational (user store for authors). Independent of US1/US2.
- **US4 (P2)**: Foundational + US3 (comment notification integration T063). Start after US3.
- **US5 (P3)**: Foundational only. Independent of US1-US4.
- **US6 (P3)**: Foundational only. Independent of US1-US5.

### Within Each User Story

- Tests MUST be written and FAIL before implementation (where tests exist)
- Domain entities before stores
- Stores before services
- Services before handlers
- Handlers before routes
- Backend before frontend (API must exist for frontend to consume)

### Parallel Opportunities

- **Phase 1**: T002, T003, T004 can all run in parallel
- **Phase 3 (US1)**: T013, T014 (tests) in parallel; T018, T019 frontend prep in parallel with backend
- **Phase 4 (US2)**: T024, T025, T026, T027 (component migrations) in parallel
- **Phase 5 (US3)**: T035, T036 (tests) in parallel; T038, T041 in parallel
- **Phase 6 (US4)**: T051, T054, T058, T064 in parallel where marked
- **Phase 7 (US5)**: T070, T073, T077 in parallel where marked
- **Phase 8 (US6)**: T082-T086 (domain entities) all in parallel; T087-T091 (stores) all in parallel; T098-T102 (frontend components) all in parallel
- **Cross-story**: US1, US2, US3, US5, US6 can all proceed in parallel after Foundational. US4 waits for US3.

---

## Parallel Example: User Story 6 (Business Analysis)

```bash
# All domain entities can be created simultaneously:
Task T082: "Define MarketAnalysis entity in backend/internal/domain/market_analysis.go"
Task T083: "Define GTMStrategy entity in backend/internal/domain/gtm_strategy.go"
Task T084: "Define ROIProjection entity in backend/internal/domain/roi_projection.go"
Task T085: "Define CompetitiveEntry entity in backend/internal/domain/competitive.go"
Task T086: "Define RiskEntry entity in backend/internal/domain/risk.go"

# All stores can be created simultaneously (after entities):
Task T087: "Market analysis store in backend/internal/store/postgres/market.go"
Task T088: "GTM strategy store in backend/internal/store/postgres/gtm.go"
Task T089: "ROI projection store in backend/internal/store/postgres/roi.go"
Task T090: "Competitive entry store in backend/internal/store/postgres/competitive.go"
Task T091: "Risk entry store in backend/internal/store/postgres/risk.go"

# All frontend components can be created simultaneously (after API exists):
Task T098: "MarketAnalysis component"
Task T099: "GTMCanvas component"
Task T100: "ROIProjection component"
Task T101: "CompetitiveMatrix component"
Task T102: "RiskMatrix component"
```

---

## Implementation Strategy

### MVP First (User Stories 1 + 2)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: US1 - User management fix (critical bug fix)
4. Complete Phase 4: US2 - UI modernization (adoption enabler)
5. **STOP and VALIDATE**: Test user management and UI independently
6. Deploy/demo if ready

### Incremental Delivery

1. Setup + Foundational -> Foundation ready
2. US1 (User management) -> Bug fixes deployed, admin functional
3. US2 (UI modernization) -> Polished interface deployed
4. US3 (Comments/activity) -> Collaboration deployed
5. US4 (Notifications) -> Proactive updates for leadership
6. US5 (MVP definition) -> Scope clarity per experiment
7. US6 (Business analysis) -> Full business intelligence
8. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: US1 (User management) + US3 (Comments)
   - Developer B: US2 (UI modernization)
   - Developer C: US5 (MVP definition) + US6 (Business analysis)
3. US4 (Notifications) starts after US3 completes
4. Stories integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story is independently completable and testable
- Backend tests required per FR-041 (service layer: state machine, scoring, user management, comments, notifications)
- Frontend tests deferred per research R7
- All new list endpoints must guard against nil slices (serialize as [] not null)
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
