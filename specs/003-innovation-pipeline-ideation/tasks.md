# Tasks: Innovation Pipeline & Ideation System

**Input**: Design documents from `/specs/003-innovation-pipeline-ideation/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/ideas.md, quickstart.md

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup

**Purpose**: Database migration, domain types, and shared infrastructure for the ideation system

- [X] T001 Create database migration 007_ideas.up.sql with pipeline_stage enum (p1_ideation, p2_hypothesis, p3_mvp, p4_productization), idea_status enum (submitted, in_progress, archived), ideas table, idea_votes table (unique constraint on idea_id+voter_id), idea_stage_transitions table, idea_categories table, idea_comments table, all indexes including GIN trigram index, and seed default categories (cost reduction, revenue growth, customer experience, operational efficiency, compliance, research) in backend/internal/store/migrations/007_ideas.up.sql
- [X] T002 Create rollback migration 007_ideas.down.sql that drops all idea tables, enums in correct dependency order in backend/internal/store/migrations/007_ideas.down.sql
- [X] T003 [P] Create PipelineStage enum type with constants (P1Ideation, P2Hypothesis, P3MVP, P4Productization), IsValid() method, stage metadata map (display name, description, order, advisory entry criteria), and stage ordering helpers (NextStage, IsAfter, IsBefore) in backend/internal/domain/pipeline.go
- [X] T004 [P] Create domain entities: Idea struct (all fields from data-model.md including vote_count, experiment_id, is_leadership_sponsored, archived_at), IdeaVote struct, IdeaStageTransition struct, IdeaCategory struct, IdeaComment struct (with Replies slice), IdeaStatus enum with IsValid(), SimilarIdea struct (id, title, score) in backend/internal/domain/idea.go

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Store layer and service layer that all user stories depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T005 Implement IdeaStore in backend/internal/store/postgres/idea.go with: Create(idea), GetByID(id, requesting_user_id) returning idea with has_voted flag, Update(idea), List(filters, sort, page, perPage, requesting_user_id) with category/stage/status filtering and vote_count/created_at/updated_at sorting, Archive(id), FindSimilar(title, problemDescription, threshold) using pg_trgm similarity
- [X] T006 Implement IdeaVoteStore methods in backend/internal/store/postgres/idea_vote.go: ToggleVote(ideaID, voterID) returning (voted bool, newCount int, err) using INSERT ON CONFLICT DELETE pattern with atomic vote_count update on ideas table
- [X] T007 [P] Implement IdeaCategoryStore methods in backend/internal/store/postgres/idea_category.go: ListCategories() returning active categories ordered by display_order, CreateCategory(name, displayOrder), UpdateCategory(id, name, displayOrder)
- [X] T008 [P] Implement IdeaStageTransitionStore methods in backend/internal/store/postgres/idea_transition.go: CreateTransition(transition), ListByIdea(ideaID) ordered by created_at DESC
- [X] T009 [P] Implement IdeaCommentStore methods in backend/internal/store/postgres/idea_comment.go: CreateComment(comment), ListByIdea(ideaID, page, perPage) with threaded replies joined, SoftDeleteComment(commentID), GetCommentByID(commentID)
- [X] T010 Create IdeaService in backend/internal/service/idea.go with store interfaces (IdeaStore, IdeaVoteStore, IdeaCategoryStore, IdeaStageTransitionStore, IdeaCommentStore), constructor NewIdeaService, and reference to ExperimentService for P1→P2 linking. Define all store interfaces in this file following existing pattern from service/comment.go
- [X] T011 Add idea TypeScript types to frontend/src/types/index.ts: PipelineStage type, IdeaStatus type, Idea interface, IdeaListItem interface (with has_voted, comment_count), IdeaDetail interface (with stage_history), IdeaVote interface, IdeaStageTransition interface, IdeaCategory interface, IdeaComment interface (with replies), CreateIdeaRequest, UpdateIdeaRequest, IdeaListParams (filters/sort/pagination), IdeaListResponse, ToggleVoteResponse, CheckDuplicatesRequest/Response, PipelineSummaryResponse, CreateIdeaCategoryRequest, AdvanceStageRequest, RegressStageRequest, FastTrackRequest, CreateIdeaCommentRequest
- [X] T012 Create idea API client in frontend/src/api/ideas.ts with functions: createIdea, getIdea, listIdeas, updateIdea, archiveIdea, checkDuplicates, toggleVote, advanceStage, regressStage, fastTrack, listComments, createComment, deleteComment, listCategories, createCategory, updateCategory, getPipelineSummary — using existing request() helper pattern from frontend/src/services/api.ts

**Checkpoint**: Foundation ready — user story implementation can now begin

---

## Phase 3: User Story 1 — Submit and Browse Ideas (Priority: P1) 🎯 MVP

**Goal**: Any authenticated user can submit ideas and browse the idea backlog with filtering and sorting

**Independent Test**: Submit 5+ ideas from different users, verify they appear in the browsable list with correct metadata, filters work by category/stage/status, duplicate detection warns on similar ideas

### Implementation for User Story 1

- [X] T013 [US1] Implement IdeaService.Create method in backend/internal/service/idea.go: validate title (required, max 255), problem_description (required), category_id (must exist), set status=submitted and stage=p1_ideation, call store.Create
- [X] T014 [US1] Implement IdeaService.Get method in backend/internal/service/idea.go: call store.GetByID with requesting user for has_voted, return full idea with stage history
- [X] T015 [US1] Implement IdeaService.List method in backend/internal/service/idea.go: pass through filters (category_id, pipeline_stage, status), sorting (vote_count, created_at, updated_at), pagination; default exclude archived unless status=archived explicitly requested
- [X] T016 [US1] Implement IdeaService.CheckDuplicates method in backend/internal/service/idea.go: call store.FindSimilar with 0.3 default threshold, return similar ideas list
- [X] T017 [US1] Implement IdeaService.Update method in backend/internal/service/idea.go: verify idea is in P1 stage (FR-031/FR-032), verify caller is submitter or editor/admin, validate fields, call store.Update
- [X] T018 [US1] Implement IdeaService.Archive method in backend/internal/service/idea.go: verify caller is submitter or editor/admin (FR-030), set status=archived and archived_at=now, call store.Archive
- [X] T019 [US1] Create IdeaHandler in backend/internal/api/handlers/idea.go with NewIdeaHandler constructor taking IdeaService. Implement handlers: CreateIdea (POST /ideas), ListIdeas (GET /ideas), GetIdea (GET /ideas/{ideaID}), UpdateIdea (PATCH /ideas/{ideaID}), ArchiveIdea (POST /ideas/{ideaID}/archive), CheckDuplicates (POST /ideas/check-duplicates) — parse params, auth checks, call service, return JSON
- [X] T020 [US1] Implement IdeaService.ListCategories, CreateCategory, UpdateCategory methods in backend/internal/service/idea.go for category management (FR-028, FR-029)
- [X] T021 [US1] Add category handler methods to IdeaHandler in backend/internal/api/handlers/idea.go: ListCategories (GET /ideas/categories), CreateCategory (POST /ideas/categories, admin only), UpdateCategory (PATCH /ideas/categories/{categoryID}, admin only)
- [X] T022 [US1] Register all idea routes in backend/internal/api/router.go: mount /api/v1/ideas group with RequireViewer for reads and creates, RequireEditor/RequireAdmin for mutations. Wire IdeaHandler into RouterConfig
- [X] T023 [US1] Wire idea store, service, and handler in backend/cmd/server/main.go: create IdeaStore(pool), IdeaService(stores, experimentService), IdeaHandler(service), pass to router config
- [X] T024 [P] [US1] Create IdeaForm component in frontend/src/components/IdeaForm/IdeaForm.tsx: Ant Design form with title (Input, max 255), problem_description (TextArea), proposed_approach (TextArea), expected_impact (TextArea), category (Select from categories API). On title+description blur, call checkDuplicates and show DuplicateWarning if results found. Submit calls createIdea. Support edit mode (pre-fill values, call updateIdea)
- [X] T025 [P] [US1] Create IdeaCard component in frontend/src/components/IdeaCard/IdeaCard.tsx: Ant Design Card showing idea title, truncated description, category tag, pipeline stage badge, vote count with upvote button, submitter name, date, leadership-sponsored badge if applicable. onClick navigates to detail page
- [X] T026 [US1] Create IdeasList page in frontend/src/pages/IdeasList.tsx: fetch ideas with useQuery (listIdeas), render list of IdeaCard components, add filter controls (category Select, pipeline stage Select, status Select), sort controls (vote count, newest, recently updated), pagination. Include "Submit Idea" button that opens IdeaForm in a modal or drawer
- [X] T027 [US1] Add /ideas route to frontend/src/App.tsx and add "Ideas" navigation item to the main layout/sidebar

**Checkpoint**: Users can submit, browse, filter, and sort ideas. Duplicate detection warns on similar ideas. Categories can be managed by admins.

---

## Phase 4: User Story 2 — Vote on Ideas (Priority: P2)

**Goal**: Users can upvote/unvote ideas with toggle behavior; idea list can be sorted by popularity

**Independent Test**: Multiple users vote on different ideas, verify vote counts update correctly, toggle removes vote, sort by "Most Voted" ranks correctly, voter identities are not exposed

### Implementation for User Story 2

- [X] T028 [US2] Implement IdeaService.ToggleVote method in backend/internal/service/idea.go: call store.ToggleVote(ideaID, voterID), return voted state and new count
- [X] T029 [US2] Add vote handler to IdeaHandler in backend/internal/api/handlers/idea.go: ToggleVote (POST /ideas/{ideaID}/vote, RequireViewer) — get user from context, call service, return {voted: bool, vote_count: int}
- [X] T030 [US2] Register vote route in backend/internal/api/router.go under /api/v1/ideas/{ideaID}/vote
- [X] T031 [US2] Add vote toggle functionality to IdeaCard component in frontend/src/components/IdeaCard/IdeaCard.tsx: upvote button with filled/outlined state based on has_voted, onClick calls toggleVote mutation, optimistic update of vote count and button state, invalidate ideas query on success
- [X] T032 [US2] Create shared useVoteMutation hook in frontend/src/api/ideas.ts that handles optimistic updates and cache invalidation for both list and detail views. Note: integration into IdeaDetail page is handled by T039 (US3)

**Checkpoint**: Users can vote/unvote ideas. Vote counts update in real-time. List sortable by vote count.

---

## Phase 5: User Story 3 — Innovation Pipeline Stages (Priority: P3)

**Goal**: Ideas progress through P1→P2→P3→P4 with audit trail; P1→P2 creates linked experiment

**Independent Test**: Create idea, advance through all 4 stages, verify transitions recorded with timestamps/rationale. Verify P1→P2 creates experiment record. Verify regression works with rationale.

### Implementation for User Story 3

- [X] T033 [US3] Implement IdeaService.AdvanceStage method in backend/internal/service/idea.go: verify caller is editor/admin, get current stage, compute next stage, require rationale. If P1→P2: call ExperimentService.Create with idea title/description/submitter as owner, set idea.experiment_id, set is_leadership_sponsored=false. Record stage transition. Update idea stage and status to in_progress. Wrap P1→P2 in transaction — rollback if experiment creation fails
- [X] T034 [US3] Implement IdeaService.RegressStage method in backend/internal/service/idea.go: verify caller is editor/admin, verify target_stage is lower than current, require rationale. Record stage transition. Update idea stage. Do NOT delete linked experiment
- [X] T035 [US3] Add stage transition handlers to IdeaHandler in backend/internal/api/handlers/idea.go: AdvanceStage (POST /ideas/{ideaID}/advance, RequireEditor), RegressStage (POST /ideas/{ideaID}/regress, RequireEditor) — parse request body with rationale/target_stage, call service, return updated idea
- [X] T036 [US3] Register stage transition routes in backend/internal/api/router.go: /api/v1/ideas/{ideaID}/advance and /api/v1/ideas/{ideaID}/regress
- [X] T037 [P] [US3] Create PipelineIndicator component in frontend/src/components/PipelineIndicator/PipelineIndicator.tsx: Ant Design Steps component showing 4 pipeline stages (P1, P2, P3, P4) with current stage highlighted. Accept currentStage prop. Show stage names and icons
- [X] T038 [P] [US3] Create StageTransition component in frontend/src/components/StageTransition/StageTransition.tsx: modal/drawer with "Advance to Next Stage" button (shows next stage name), "Return to Previous Stage" button with stage selector, rationale TextArea (required). Calls advanceStage or regressStage API. Only visible to editors/admins. Show confirmation before P1→P2 ("This will create an experiment")
- [X] T039 [US3] Create IdeaDetail page in frontend/src/pages/IdeaDetail.tsx: fetch idea detail with useQuery (getIdea), show full idea fields, PipelineIndicator, vote button (from US2), stage history timeline (Ant Design Timeline), StageTransition controls for editors/admins, link to experiment if experiment_id exists. Add edit button (opens IdeaForm in edit mode, only for P1 ideas by submitter/editor/admin), archive button
- [X] T040 [US3] Add /ideas/:ideaID route to frontend/src/App.tsx

**Checkpoint**: Ideas can be advanced/regressed through pipeline stages. P1→P2 creates linked experiment. Stage history is auditable.

---

## Phase 6: User Story 4 — Leadership Fast-Track (Priority: P4)

**Goal**: Admins can bypass voting and fast-track ideas directly to any pipeline stage

**Independent Test**: Admin creates idea and fast-tracks to P2, verify leadership-sponsored badge appears, experiment created, action recorded in history

### Implementation for User Story 4

- [X] T041 [US4] Implement IdeaService.FastTrack method in backend/internal/service/idea.go: verify caller is admin, validate target_stage (P2/P3/P4), require rationale. Set is_leadership_sponsored=true. If target is P2+ and no experiment_id: create experiment via ExperimentService. Record stage transition with is_fast_track=true. Update idea stage
- [X] T042 [US4] Add fast-track handler to IdeaHandler in backend/internal/api/handlers/idea.go: FastTrack (POST /ideas/{ideaID}/fast-track, RequireAdmin) — parse target_stage and rationale, call service, return updated idea
- [X] T043 [US4] Register fast-track route in backend/internal/api/router.go: /api/v1/ideas/{ideaID}/fast-track
- [X] T044 [US4] Add fast-track controls to StageTransition component in frontend/src/components/StageTransition/StageTransition.tsx: "Fast-Track" button (admin only) with stage selector dropdown (P2, P3, P4) and rationale input. Show leadership-sponsored badge preview
- [X] T045 [US4] Update IdeaForm component in frontend/src/components/IdeaForm/IdeaForm.tsx to support "Create and Fast-Track" workflow for admins (FR-021): add optional fast-track section with target stage selector, only visible to admin users. On submit: create idea then immediately call fastTrack

**Checkpoint**: Admins can fast-track ideas. Leadership-sponsored badge visible in list and detail views.

---

## Phase 7: User Story 5 — Idea Comments and Discussion (Priority: P5)

**Goal**: Users can discuss ideas with threaded comments

**Independent Test**: Add comments and replies to an idea, verify threaded display renders correctly with author names and timestamps

### Implementation for User Story 5

- [X] T046 [US5] Implement IdeaService comment methods in backend/internal/service/idea.go: CreateComment (validate content max 5000 chars, optional parent_id for threading), ListComments (paginated with threaded replies), DeleteComment (soft-delete, verify author or editor/admin)
- [X] T047 [US5] Add comment handlers to IdeaHandler in backend/internal/api/handlers/idea.go: ListIdeaComments (GET /ideas/{ideaID}/comments, RequireViewer), CreateIdeaComment (POST /ideas/{ideaID}/comments, RequireViewer), DeleteIdeaComment (DELETE /ideas/{ideaID}/comments/{commentID})
- [X] T048 [US5] Register comment routes in backend/internal/api/router.go under /api/v1/ideas/{ideaID}/comments
- [X] T049 [US5] Create IdeaComments component in frontend/src/components/IdeaComments/IdeaComments.tsx: fetch comments with useQuery (listComments), render threaded comments (Ant Design Comment/List), reply form (TextArea + submit), new comment form at top, soft-delete button for own comments. Follow same pattern as existing experiment comments
- [X] T050 [US5] Add IdeaComments component to IdeaDetail page in frontend/src/pages/IdeaDetail.tsx below the idea content section

**Checkpoint**: Ideas have threaded discussion. Comments display with author names, timestamps, and nesting.

---

## Phase 8: Dashboard Integration & Polish

**Purpose**: Pipeline summary on dashboard, seed data, and cross-cutting polish

- [X] T051 Implement IdeaService.GetPipelineSummary method in backend/internal/service/idea.go: query count of non-archived ideas per pipeline stage, total ideas, total votes. Return PipelineSummary struct
- [X] T052 Add pipeline summary handler to IdeaHandler in backend/internal/api/handlers/idea.go: GetPipelineSummary (GET /ideas/pipeline-summary, RequireViewer). Register route in router.go
- [X] T053 [P] Create PipelineSummary component in frontend/src/components/PipelineSummary/PipelineSummary.tsx: Ant Design Card with 4-column layout showing each pipeline stage name, count badge, and click handler to navigate to /ideas?pipeline_stage={stage}. Include total ideas and total votes summary
- [X] T054 Add PipelineSummary component to the main dashboard page in frontend/src/pages/Dashboard.tsx (or equivalent portfolio page) — render above or alongside existing experiment portfolio KPIs
- [X] T055 Update deploy/docker-compose/seed.sql to add idea seed data: 8+ ideas across categories and pipeline stages, votes from different users, 1 leadership-sponsored idea, 1 archived idea, stage transitions with rationale, comments with threaded replies, 1 idea linked to an existing experiment
- [X] T056 Performance validation: seed 500+ ideas and 5000+ votes using a SQL script, verify idea list endpoint returns 100+ ideas with vote counts in under 2 seconds (SC-002) and pipeline summary responds within 5 seconds (SC-005). Verify no degradation at SC-008 scale

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 completion — BLOCKS all user stories
- **US1 (Phase 3)**: Depends on Phase 2 — MVP, must complete first
- **US2 (Phase 4)**: Depends on Phase 2 — can run in parallel with US1 (different files)
- **US3 (Phase 5)**: Depends on Phase 2 — needs experiment service for P1→P2 linking
- **US4 (Phase 6)**: Depends on US3 (uses stage transition infrastructure and experiment linking)
- **US5 (Phase 7)**: Depends on Phase 2 — can run in parallel with US1/US2/US3
- **Dashboard (Phase 8)**: Depends on US1 at minimum for idea data to display

### User Story Dependencies

- **US1 (Submit & Browse)**: Independent after Phase 2. **Start here.**
- **US2 (Voting)**: Independent after Phase 2. Can run in parallel with US1 (vote store is separate, vote UI integrates into IdeaCard)
- **US3 (Pipeline Stages)**: Independent after Phase 2 for backend. Frontend IdeaDetail page is created here, which US2 and US5 add to
- **US4 (Fast-Track)**: Depends on US3 — extends stage transition logic
- **US5 (Comments)**: Independent after Phase 2. Comment store/service are self-contained

### Within Each User Story

- Domain/store before service
- Service before handler
- Handler before route registration
- Backend before frontend (API must exist for frontend to call)
- Core implementation before integration

### Parallel Opportunities

**Phase 1** (all [P] tasks):
- T003 (pipeline.go) and T004 (idea.go) can run in parallel

**Phase 2** (after T005):
- T007 (idea_category.go), T008 (idea_transition.go), T009 (idea_comment.go) can run in parallel (separate files)
- T006 (idea_vote.go) can also run in parallel but depends on ideas table from T005

**US1** (after T019):
- T024 (IdeaForm) and T025 (IdeaCard) can run in parallel

**US3** (after T036):
- T037 (PipelineIndicator) and T038 (StageTransition) can run in parallel

---

## Parallel Example: User Story 1

```bash
# Backend models (Phase 1, parallel):
Task: T003 "Create PipelineStage enum in backend/internal/domain/pipeline.go"
Task: T004 "Create Idea domain entities in backend/internal/domain/idea.go"

# Backend stores (Phase 2, parallel after T005):
Task: T006 "Vote store in backend/internal/store/postgres/idea_vote.go"
Task: T007 "Category store in backend/internal/store/postgres/idea_category.go"
Task: T008 "Transition store in backend/internal/store/postgres/idea_transition.go"
Task: T009 "Comment store in backend/internal/store/postgres/idea_comment.go"

# Frontend components (US1, parallel):
Task: T024 "IdeaForm component in frontend/src/components/IdeaForm/IdeaForm.tsx"
Task: T025 "IdeaCard component in frontend/src/components/IdeaCard/IdeaCard.tsx"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (migrations + domain types)
2. Complete Phase 2: Foundational (store + service + API client + types)
3. Complete Phase 3: User Story 1 (submit, browse, filter, sort, edit, archive, duplicate detection, categories)
4. **STOP and VALIDATE**: Test idea submission, browsing, filtering independently
5. Deploy/demo — users can now start submitting ideas

### Incremental Delivery

1. Setup + Foundational → Foundation ready
2. Add US1 (Submit & Browse) → Test independently → Deploy (MVP!)
3. Add US2 (Voting) → Test independently → Deploy (ideas now have prioritization signal)
4. Add US3 (Pipeline Stages) → Test independently → Deploy (ideas can become experiments)
5. Add US4 (Fast-Track) → Test independently → Deploy (leadership can champion ideas)
6. Add US5 (Comments) → Test independently → Deploy (collaborative discussion)
7. Add Dashboard Integration → Deploy (pipeline visibility for all)

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Migration number 007 follows the existing sequence (001-006 from features 001/002)
- Idea comments follow the same threaded pattern as experiment comments (feature 002)
- Vote toggle uses INSERT ON CONFLICT DELETE pattern for atomicity
- P1→P2 transition wraps experiment creation in a transaction for rollback safety
- Pipeline stages are Go constants (not a DB table) since they are fixed
- Categories are a DB table since they are admin-configurable
