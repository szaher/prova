# Implementation Plan: Portfolio Timeline Views

**Branch**: `004-timeline-views` | **Date**: 2026-03-15 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/004-timeline-views/spec.md`

## Summary

Add three temporal visualization views to the AI Experiment Hub: (1) an Activity Feed showing a chronological stream of portfolio events from a dedicated `activity_events` table, (2) an Experiment Lifecycle Timeline rendering Gantt-style bars from experiment history data, and (3) a Pipeline Progression Timeline showing idea stage dwell times. All views are read-only, use existing auth, and require no new external dependencies. A migration backfills historical events into the new `activity_events` table.

## Technical Context

**Language/Version**: Go 1.22+ (backend), TypeScript 5.x (frontend)
**Primary Dependencies**: Go chi router, pgx (PostgreSQL driver), golang-migrate; React 18, Vite, TanStack Query, Ant Design 5.x
**Storage**: PostgreSQL 16 (existing) — new `activity_events` table + migration backfill
**Testing**: Go test (backend), manual verification (frontend)
**Target Platform**: Internal web application, containerized deployment
**Project Type**: Web service (Go backend serving API + static frontend)
**Performance Goals**: All timeline views load within 3 seconds for up to 200 experiments and 500 ideas (SC-004)
**Constraints**: No new external dependencies; charts built with pure SVG/CSS (consistent with existing DashboardCharts approach)
**Scale/Scope**: ~200 experiments, ~500 ideas, ~5000 activity events at projected 1-year scale

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Applies? | Assessment |
|-----------|----------|------------|
| I. Registry-First Portfolio | No | Timeline views are read-only visualizations; they do not affect experiment creation or status management. |
| II. Evidence Before Advocacy | Yes | Timeline views surface evidence (metrics, decisions, spend) in temporal context. They enhance evidence visibility without bypassing it. **PASS** |
| III. Single Accountable Owner | No | Timeline views display owner information but do not modify ownership or assignment. |
| IV. Lightweight by Default | Yes | This feature adds zero new mandatory fields or approval steps. The `activity_events` table is populated automatically — no manual entry required. **PASS** |
| V. GitOps-Compatible, Secure-by-Default | Yes | New table stores operational metadata only (event types, entity references, actor names, timestamps). No sensitive data stored. Existing RBAC applies — all authenticated users can view (consistent with existing portfolio access). **PASS** |

**Gate result**: PASS — no violations.

## Project Structure

### Documentation (this feature)

```text
specs/004-timeline-views/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   └── timeline-api.md
└── tasks.md             # Phase 2 output (/speckit.tasks)
```

### Source Code (repository root)

```text
backend/
├── internal/
│   ├── domain/
│   │   └── activity.go              # ActivityEvent domain model
│   ├── store/
│   │   ├── postgres/
│   │   │   ├── activity.go          # ActivityEventStore implementation
│   │   │   └── activity_writer.go   # Helper to write events from services
│   │   └── migrations/
│   │       ├── 008_activity_events.up.sql    # Schema + backfill
│   │       └── 008_activity_events.down.sql
│   ├── service/
│   │   ├── activity.go              # ActivityService (query + write)
│   │   └── activity_writer.go       # Event writer injected into existing services
│   └── api/
│       └── handlers/
│           └── timeline.go          # Timeline API handler (3 endpoints)

frontend/
├── src/
│   ├── pages/
│   │   └── Timeline.tsx             # Timeline page with tabs
│   ├── components/
│   │   ├── ActivityFeed/
│   │   │   ├── ActivityFeed.tsx     # Activity feed component
│   │   │   └── index.ts
│   │   ├── LifecycleTimeline/
│   │   │   ├── LifecycleTimeline.tsx  # Gantt-style experiment view
│   │   │   └── index.ts
│   │   └── PipelineProgression/
│   │       ├── PipelineProgression.tsx  # Idea stage dwell view
│   │       └── index.ts
│   └── services/
│       └── api.ts                   # Add timeline API methods
```

**Structure Decision**: Follows existing project conventions — domain model in `domain/`, store in `store/postgres/`, service layer, handler in `api/handlers/`, frontend components in `components/` with page in `pages/`. No new directories outside established patterns.

## Complexity Tracking

No constitution violations to justify.
