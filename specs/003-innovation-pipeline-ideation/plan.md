# Implementation Plan: Innovation Pipeline & Ideation System

**Branch**: `003-innovation-pipeline-ideation` | **Date**: 2026-03-15 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/003-innovation-pipeline-ideation/spec.md`

## Summary

Add a four-pillar innovation pipeline (P1 Ideation → P2 Hypothesis Validation → P3 MVP → P4 Productization) and a collaborative ideation system to the AI Experiment Hub. Users can submit ideas, vote to surface the best ones, and editors/admins can advance ideas through pipeline stages. When ideas reach P2, they automatically become experiments in the existing system. Leadership can fast-track strategic ideas directly to any stage. The feature extends the existing Go backend + React frontend + PostgreSQL architecture with new domain entities, API endpoints, and frontend pages.

## Technical Context

**Language/Version**: Go 1.22+ (backend API), TypeScript 5.x (frontend)
**Primary Dependencies**: Go chi router, pgx (PostgreSQL driver), golang-migrate, React 18, Vite, TanStack Query, Ant Design 5.x
**Storage**: PostgreSQL 16 (pg_trgm extension already enabled for duplicate detection)
**Testing**: Go testing + testify (backend), Vitest + React Testing Library (frontend)
**Target Platform**: Linux containers on OpenShift, GitOps-managed via Argo CD
**Project Type**: Web application (API + SPA frontend)
**Performance Goals**: <500ms p95 API response; idea list renders <2s for 100+ ideas with vote counts (SC-002); pipeline summary updates <5s (SC-005)
**Constraints**: OpenShift-hosted, RBAC via OIDC (admin/editor/viewer), no sensitive payload storage, reuse existing experiment creation service for P1→P2 linking
**Scale/Scope**: 500+ ideas, 5000+ votes (SC-008), 6 default categories, 4 fixed pipeline stages

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Evidence |
|-----------|--------|----------|
| I. Registry-First Portfolio | PASS | Ideas that advance to P2 automatically create experiment records (FR-016), preserving the registry. Ideas in P1 are pre-registry proposals — they do not bypass experiment registration. The bidirectional link (FR-017) ensures traceability. |
| II. Evidence Before Advocacy | PASS | Ideas are proposals, not experiments. When an idea becomes an experiment (P1→P2), it enters the existing evidence-based workflow with hypothesis, metrics, and decisions. The ideation system adds a structured funnel before evidence collection begins. |
| III. Single Accountable Owner | PASS | Each idea has a single submitter. When an idea creates an experiment, the submitter becomes the experiment owner (FR-016). Existing owner-change audit trail applies to the experiment. |
| IV. Lightweight by Default | PASS | Idea submission requires only title, problem description, and category — minimal ceremony. Voting is a single click. Stage advancement requires only a rationale. No mandatory approval workflows. Advisory entry criteria are not enforced (clarification). Categories are the only configurable reference data. |
| V. GitOps-Compatible, Secure-by-Default | PASS | All data stored in PostgreSQL with existing export capability. RBAC enforced via existing OIDC middleware. Vote anonymity preserved (FR-011 — no voter identity exposure). No sensitive data stored. Standard chi router endpoints follow existing patterns. |

No violations. No complexity tracking entries needed.

## Project Structure

### Documentation (this feature)

```text
specs/003-innovation-pipeline-ideation/
├── plan.md              # This file
├── spec.md              # Feature specification
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── ideas.md         # API contract
├── checklists/
│   └── requirements.md  # Spec quality checklist
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go                    # Updated: wire idea stores, services, handlers
├── internal/
│   ├── api/
│   │   ├── router.go                  # Updated: register /api/v1/ideas routes
│   │   └── handlers/
│   │       └── idea.go                # NEW: idea CRUD, vote, stage transitions, fast-track
│   ├── domain/
│   │   ├── idea.go                    # NEW: Idea, IdeaVote, IdeaStageTransition, IdeaCategory entities
│   │   └── pipeline.go               # NEW: PipelineStage enum, stage metadata
│   ├── service/
│   │   └── idea.go                    # NEW: idea business logic, vote toggle, stage advancement, experiment linking
│   └── store/
│       ├── postgres/
│       │   ├── idea.go                # NEW: idea CRUD persistence (create, get, list, update, archive, find similar)
│       │   ├── idea_vote.go           # NEW: vote toggle with atomic count update
│       │   ├── idea_category.go       # NEW: category CRUD
│       │   ├── idea_transition.go     # NEW: stage transition persistence
│       │   ├── idea_comment.go        # NEW: idea comment persistence (threaded)
│       │   └── idea_test.go           # NEW: integration tests
│       └── migrations/
│           ├── 007_ideas.up.sql       # NEW: ideas tables, enums, indexes, category seeds
│           └── 007_ideas.down.sql     # NEW: rollback

frontend/
├── src/
│   ├── api/
│   │   └── ideas.ts                   # NEW: idea API client functions
│   ├── types/
│   │   └── index.ts                   # Updated: idea types added
│   ├── pages/
│   │   ├── IdeasList.tsx              # NEW: browsable idea list with filters/sorting
│   │   └── IdeaDetail.tsx             # NEW: idea detail with voting, pipeline, comments
│   ├── components/
│   │   ├── IdeaForm/
│   │   │   └── IdeaForm.tsx           # NEW: create/edit idea form with duplicate check
│   │   ├── IdeaCard/
│   │   │   └── IdeaCard.tsx           # NEW: idea list item with vote button
│   │   ├── PipelineIndicator/
│   │   │   └── PipelineIndicator.tsx  # NEW: visual 4-stage pipeline indicator
│   │   ├── PipelineSummary/
│   │   │   └── PipelineSummary.tsx    # NEW: dashboard pipeline overview widget
│   │   ├── StageTransition/
│   │   │   └── StageTransition.tsx    # NEW: advance/regress/fast-track modals
│   │   └── IdeaComments/
│   │       └── IdeaComments.tsx       # NEW: threaded comments for ideas
│   └── App.tsx                        # Updated: add /ideas routes

deploy/
└── docker-compose/
    └── seed.sql                       # Updated: add idea seed data
```

**Structure Decision**: Extends the existing web application structure (backend/ + frontend/) established in features 001 and 002. New idea-related code is organized in parallel to existing experiment code — separate domain, service, store, and handler files. Frontend follows the same page + component pattern with Ant Design.
