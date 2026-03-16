# Tasks: Portfolio Timeline Views

**Input**: Design documents from `/specs/004-timeline-views/`
**Prerequisites**: plan.md (required), spec.md (required), research.md, data-model.md, contracts/timeline-api.md, quickstart.md

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup

**Purpose**: Database migration and shared domain model

- [x] T001 Create ActivityEvent domain model with event types, entity types, and response structs in backend/internal/domain/activity.go
- [x] T002 Create migration 008_activity_events.up.sql with activity_events table schema (id UUID PK, event_type TEXT, entity_type TEXT, entity_id UUID, entity_title TEXT, actor_id TEXT, actor_name TEXT, summary TEXT, metadata JSONB, created_at TIMESTAMPTZ) and indexes (created_at DESC, entity_type+entity_id, event_type) in backend/internal/store/migrations/008_activity_events.up.sql
- [x] T003 [P] Create migration 008_activity_events.down.sql to drop activity_events table in backend/internal/store/migrations/008_activity_events.down.sql
- [x] T004 Add SQL backfill statements to 008_activity_events.up.sql: INSERT...SELECT from history_entries (experiment_created via status_change where it's the first entry, status_changed, owner_changed, metric_updated via metric_update), decisions (decision_recorded), spend_records (spend_added), artifacts (artifact_added), idea_stage_transitions (idea_stage_transition), and ideas (idea_submitted) to populate activity_events with historical data

**Checkpoint**: Migration ready, domain model defined

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Store layer and service layer that all timeline endpoints depend on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [x] T005 Implement ActivityEventStore in backend/internal/store/postgres/activity.go with methods: ListEvents(ctx, filters) returning paginated events, CountEvents(ctx, filters) returning total count. Support filtering by event_type, entity_type, from/to date range, and pagination (page, per_page with max 100)
- [x] T006 Implement ActivityWriter helper in backend/internal/store/postgres/activity_writer.go with method WriteEvent(ctx, event ActivityEvent) that inserts a row into activity_events table
- [x] T007 Implement ActivityService in backend/internal/service/activity.go with methods: ListActivity(ctx, filters), GetLifecycleData(ctx, filters), GetPipelineData(ctx, filters). ListActivity delegates to ActivityEventStore. GetLifecycleData queries experiments + history_entries to compute lifecycle segments. GetPipelineData queries ideas + idea_stage_transitions to compute stage dwells and aggregates
- [x] T008 Implement ActivityWriter service in backend/internal/service/activity_writer.go with RecordEvent method that wraps store.WriteEvent. This will be injected into ExperimentService and IdeaService for event emission on mutations
- [x] T009 Register ActivityEventStore, ActivityService, and ActivityWriter in the application wiring (where stores/services are initialized) and inject ActivityWriter into existing ExperimentService and IdeaService
- [x] T010 Create timeline API handler skeleton in backend/internal/api/handlers/timeline.go with TimelineHandler struct holding ActivityService reference, and register routes: GET /api/v1/timeline/activity, GET /api/v1/timeline/lifecycle, GET /api/v1/timeline/pipeline on the chi router

**Checkpoint**: Foundation ready — store, service, handler skeleton, and writer injection complete

---

## Phase 3: User Story 1 — Activity Feed (Priority: P1) 🎯 MVP

**Goal**: Chronological feed of recent portfolio events with filtering and pagination

**Independent Test**: Navigate to Timeline page Activity tab, verify events appear in reverse chronological order, filter by event type and time range, paginate through results, click event to navigate to entity detail

### Implementation for User Story 1

- [x] T011 [US1] Implement HandleListActivity in backend/internal/api/handlers/timeline.go: parse query params (event_type, entity_type, from, to, page, per_page), call ActivityService.ListActivity, return JSON response per contract (events array with pagination metadata)
- [x] T012 [US1] Wire activity event writing into ExperimentService mutations in backend/internal/service/experiment.go: call ActivityWriter.RecordEvent after CreateExperiment (experiment_created), UpdateStatus (status_changed), RecordDecision (decision_recorded), AddSpend (spend_added), AddArtifact (artifact_added), ChangeOwner (owner_changed)
- [x] T013 [US1] Wire activity event writing into IdeaService mutations in backend/internal/service/idea.go: call ActivityWriter.RecordEvent after SubmitIdea (idea_submitted), TransitionStage (idea_stage_transition), and after vote count crosses threshold (idea_vote_milestone)
- [x] T014 [US1] Add timeline API client methods to frontend/src/services/api.ts: fetchActivityEvents(params), fetchLifecycleData(params), fetchPipelineData(params) calling the three timeline endpoints
- [x] T015 [US1] Create ActivityFeed component in frontend/src/components/TimelineActivityFeed/TimelineActivityFeed.tsx: render paginated list of events with event type icon (use Ant Design icons mapped to event types), summary text, actor name, relative timestamp (using dayjs), and clickable entity title linking to /experiments/:id or /ideas/:id
- [x] T016 [US1] Create frontend/src/components/TimelineActivityFeed/index.ts barrel export
- [x] T017 [US1] Add event type filter (Select dropdown with options: All, Experiment Created, Status Changed, Decision Recorded, Spend Added, Artifact Added, Owner Changed, Idea Submitted, Stage Transition, Vote Milestone, Metric Updated) and entity type filter (All, Experiments, Ideas) to ActivityFeed component
- [x] T018 [US1] Add time range filter to ActivityFeed component with presets (Today, Last 7 days, Last 30 days, Last 90 days) using Ant Design DatePicker.RangePicker
- [x] T019 [US1] Add pagination to ActivityFeed component: display page controls (Ant Design Pagination) or "Load More" button, default 25 per page
- [x] T020 [US1] Create Timeline page in frontend/src/pages/Timeline.tsx with Ant Design Tabs component (Activity, Lifecycle, Pipeline), defaulting to Activity tab. Import and render ActivityFeed in the Activity tab
- [x] T021 [US1] Add "Timeline" navigation entry to the sidebar/nav component linking to /timeline route, and register /timeline route in the app router
- [x] T022 [US1] Add empty state to ActivityFeed when no events match filters: display Ant Design Empty component with guidance text "No activity events found for the selected filters"

**Checkpoint**: Activity Feed fully functional — events display, filter, paginate, link to entities

---

## Phase 4: User Story 2 — Experiment Lifecycle Timeline (Priority: P2)

**Goal**: Gantt-style visualization showing each experiment's duration with status-colored segments

**Independent Test**: Navigate to Timeline > Lifecycle tab, verify experiments render as horizontal bars with color-coded status segments, sort by duration/start date, filter by status/team, hover for tooltip details, click to navigate to experiment

### Implementation for User Story 2

- [x] T023 [US2] Implement HandleGetLifecycle in backend/internal/api/handlers/timeline.go: parse query params (status, team, sort, order), call ActivityService.GetLifecycleData, return JSON response per contract (experiments array with segments, total count)
- [x] T024 [US2] Implement GetLifecycleData in backend/internal/service/activity.go: query experiments table joined with history_entries (entry_type='status_change') to compute lifecycle segments. For each experiment, build ordered list of LifecycleSegments from created_at through successive status changes. Calculate duration_days. Apply status/team filters and sorting
- [x] T025 [US2] Create LifecycleTimeline component in frontend/src/components/LifecycleTimeline/LifecycleTimeline.tsx: render SVG-based Gantt chart where each experiment is a row with a horizontal bar. Map status to colors (proposed=gray, active=blue, under_review=orange, decided=green/red based on outcome, archived=light gray). Bar width proportional to duration on a shared time axis. Render transition markers (dots or vertical lines) at segment boundaries where status changes occurred (FR-009)
- [x] T026 [US2] Create frontend/src/components/LifecycleTimeline/index.ts barrel export
- [x] T027 [US2] Add sort controls to LifecycleTimeline: Ant Design Select with options (Start Date, Duration, Status, Team) and order toggle (Asc/Desc)
- [x] T028 [US2] Add filter controls to LifecycleTimeline: status filter (Select with experiment statuses) and team filter (Select with team names extracted from data)
- [x] T029 [US2] Add tooltip on hover over experiment bars showing: title, owner, team, duration in days, current status, decision outcome (if decided). Use Ant Design Tooltip or custom positioned div
- [x] T030 [US2] Add click handler on experiment bars to navigate to /experiments/:id detail page
- [x] T031 [US2] Add decision outcome markers at the end of decided experiment bars (distinct icon or color indicator for Stop/Continue/Standardize/Productize)
- [x] T032 [US2] Import and render LifecycleTimeline in the Lifecycle tab of frontend/src/pages/Timeline.tsx

**Checkpoint**: Lifecycle Timeline fully functional — Gantt bars render, sort, filter, tooltip, navigation

---

## Phase 5: User Story 3 — Pipeline Progression Timeline (Priority: P3)

**Goal**: Visualization of idea stage progression with dwell times and aggregate statistics

**Independent Test**: Navigate to Timeline > Pipeline tab, verify ideas render as horizontal tracks with stage-colored segments, aggregate stats display (avg dwell, count per stage, throughput), stalled ideas highlighted, filter by category, click to navigate to idea

### Implementation for User Story 3

- [x] T033 [US3] Implement HandleGetPipeline in backend/internal/api/handlers/timeline.go: parse query params (category_id, include_archived), call ActivityService.GetPipelineData, return JSON response per contract (ideas array with stages, aggregate stats, total count)
- [x] T034 [US3] Implement GetPipelineData in backend/internal/service/activity.go: query ideas table joined with idea_stage_transitions and idea_categories. For each idea, build ordered StageDwell list computing dwell_days and is_stalled (>30 days in current stage). Calculate aggregates: avg_dwell_days per stage, count_per_stage, throughput_p4_last_90_days. Apply category filter and include_archived logic
- [x] T035 [US3] Create PipelineProgression component in frontend/src/components/PipelineProgression/PipelineProgression.tsx: render SVG/CSS visualization where each idea is a horizontal track with colored segments per pipeline stage. Use consistent stage colors: P1=blue (#1890ff), P2=orange (#fa8c16), P3=green (#52c41a), P4=purple (#722ed1). Segment width proportional to dwell time
- [x] T036 [US3] Create frontend/src/components/PipelineProgression/index.ts barrel export
- [x] T037 [US3] Add aggregate statistics panel to PipelineProgression: display avg dwell time per stage, count of ideas per stage, and pipeline throughput (ideas reaching P4 in last 90 days) using Ant Design Statistic or custom layout
- [x] T038 [US3] Add stalled idea highlighting in PipelineProgression: visually distinguish ideas with is_stalled=true (e.g., pulsing border, warning icon, or distinct background color) with a tooltip explaining "In [stage] for [N] days (>30 day threshold)"
- [x] T039 [US3] Add category filter to PipelineProgression: Ant Design Select populated from idea categories, filters displayed ideas and recalculates aggregate stats
- [x] T040 [US3] Add click handler on idea tracks to navigate to /ideas/:id detail page
- [x] T041 [US3] Import and render PipelineProgression in the Pipeline tab of frontend/src/pages/Timeline.tsx

**Checkpoint**: Pipeline Progression fully functional — stage tracks render, aggregates display, stalled highlighted, category filter, navigation

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final integration, edge cases, and refinements

- [x] T042 [P] Wire metric_updated event writing into experiment metric recording flow: when a metric value is recorded via history_entries with entry_type='metric_update', emit an activity event. Add to the relevant handler in backend/internal/api/handlers/decisions.go
- [x] T043 [P] Add empty states to LifecycleTimeline and PipelineProgression components when no data matches filters
- [x] T044 Add loading states (Ant Design Spin) to all three timeline components while data is being fetched
- [x] T045 Update seed data in deploy/docker-compose/seed.sql to include sample activity_events rows for development/demo purposes
- [x] T046 Performance validation: run representative queries against the three timeline endpoints with seed data at projected scale (~200 experiments, ~500 ideas, ~5000 events). Verify all responses return within 3 seconds (SC-004). Add database indexes or query optimizations if needed
- [x] T047 Verify all three timeline views render correctly with seed data by rebuilding Docker image and testing navigation

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Phase 1 completion — BLOCKS all user stories
- **User Story 1 (Phase 3)**: Depends on Phase 2 — provides Activity Feed (MVP)
- **User Story 2 (Phase 4)**: Depends on Phase 2 — independent of US1 (different endpoint/component)
- **User Story 3 (Phase 5)**: Depends on Phase 2 — independent of US1 and US2
- **Polish (Phase 6)**: Depends on all user stories being complete

### User Story Dependencies

- **US1 (Activity Feed)**: Depends on Phase 2 only. No dependency on US2 or US3
- **US2 (Lifecycle Timeline)**: Depends on Phase 2 only. Shares Timeline.tsx page with US1 but tab structure is independent
- **US3 (Pipeline Progression)**: Depends on Phase 2 only. Shares Timeline.tsx page with US1/US2 but tab structure is independent

### Within Each User Story

- Backend handler before frontend component (API must exist for frontend to call)
- Service implementation before handler (handler delegates to service)
- Core component before filters/interactions
- Navigation/routing as final step in each story

### Parallel Opportunities

- T002 and T003 (up/down migrations) can run in parallel
- T005 and T006 (store and writer) can run in parallel
- US1, US2, US3 can all proceed in parallel after Phase 2 (if team capacity allows)
- T015/T016 and T017/T018/T019 (component creation then feature additions) are sequential within US1
- T042 and T043 (polish tasks on different files) can run in parallel

---

## Parallel Example: User Story 1

```bash
# After Phase 2, launch backend and frontend in parallel:
# Backend (sequential):
Task: "T011 - Implement HandleListActivity handler"
Task: "T012 - Wire events into ExperimentService"
Task: "T013 - Wire events into IdeaService"

# Frontend (after T011 completes, or mock API):
Task: "T014 - Add timeline API client methods"
Task: "T015 - Create ActivityFeed component"
Task: "T016 - Create barrel export"
# Then sequential additions:
Task: "T017 - Add event type filter"
Task: "T018 - Add time range filter"
Task: "T019 - Add pagination"
Task: "T020 - Create Timeline page with tabs"
Task: "T021 - Add navigation entry and route"
Task: "T022 - Add empty state"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup (migration + domain model)
2. Complete Phase 2: Foundational (store, service, handler skeleton, writer injection)
3. Complete Phase 3: User Story 1 (Activity Feed)
4. **STOP and VALIDATE**: Test Activity Feed independently — verify events appear, filter, paginate
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 (Activity Feed) → Test → Deploy (MVP!)
3. Add User Story 2 (Lifecycle Timeline) → Test → Deploy
4. Add User Story 3 (Pipeline Progression) → Test → Deploy
5. Polish phase → Final deploy

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (Activity Feed)
   - Developer B: User Story 2 (Lifecycle Timeline)
   - Developer C: User Story 3 (Pipeline Progression)
3. Stories complete and integrate independently via shared Timeline.tsx tabs

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story is independently completable and testable
- Pure SVG/CSS for charts — no external chart library dependency
- Migration includes backfill so timeline has data from day one
- ActivityWriter injection keeps event emission co-located with business logic
- All endpoints require existing auth middleware — no new auth work needed
