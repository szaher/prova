# Implementation Plan: AI Experiment Hub MVP

**Branch**: `001-experiment-hub-mvp` | **Date**: 2026-03-13 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-experiment-hub-mvp/spec.md`

## Summary

Build an internal experiment control plane that lets teams register AI experiments, assign accountable owners, track spend and metrics, record evidence-based decisions (Stop/Continue/Standardize/Productize), and view a comparable portfolio dashboard. The MVP includes a Go backend API with PostgreSQL storage, a React frontend for the portfolio view and experiment management, and inbound webhook support for GitHub and Jira integrations. Deployment targets OpenShift via Argo CD GitOps.

## Technical Context

**Language/Version**: Go 1.22+ (backend API), TypeScript 5.x (frontend)
**Primary Dependencies**: Go chi router, pgx (PostgreSQL driver), golang-migrate (schema migrations), React 18, Vite, TanStack Query
**Storage**: PostgreSQL 16
**Testing**: Go testing + testify (backend), Vitest + React Testing Library (frontend)
**Target Platform**: Linux containers on OpenShift, GitOps-managed via Argo CD
**Project Type**: Web application (API + SPA frontend)
**Performance Goals**: <500ms p95 API response at 100 concurrent users; portfolio view renders <2s for 200 experiments
**Constraints**: OpenShift-hosted, no external SaaS dependencies for core functionality, RBAC via organization IdP (OIDC), no sensitive prompt/dataset storage
**Scale/Scope**: Up to 200 experiments, 100 concurrent users, 5 scoring dimensions per experiment

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Evidence |
|-----------|--------|----------|
| I. Registry-First Portfolio | PASS | FR-001 through FR-003 enforce experiment creation with required metadata. FR-015 detects duplicates. FR-014 flags incomplete records. |
| II. Evidence Before Advocacy | PASS | FR-002 requires hypothesis + baseline before review-ready. FR-007/FR-008 capture hypothesis and metrics. FR-016/FR-017 enforce decision with rationale. FR-021 surfaces incomplete experiments. |
| III. Single Accountable Owner | PASS | FR-005 enforces exactly one owner. FR-006 retains ownership history. FR-019 flags stale experiments. Edge cases cover owner departure. |
| IV. Lightweight by Default | PASS | MVP uses minimum required fields per FR-002. No multi-step approval flows. Five scoring dimensions with equal default weights. Webhook integration reduces manual entry (FR-026). No heavyweight workflow engine. |
| V. GitOps-Compatible, Secure-by-Default | PASS | PostgreSQL with export capability. OpenShift + Argo CD deployment. RBAC with three roles (FR-022). No sensitive payload storage (FR-023). Webhook secrets managed via K8s secrets. |

No violations. No complexity tracking entries needed.

## Project Structure

### Documentation (this feature)

```text
specs/001-experiment-hub-mvp/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   ├── experiments.md
│   ├── portfolio.md
│   ├── decisions.md
│   ├── webhooks.md
│   └── auth.md
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── api/
│   │   ├── router.go
│   │   ├── middleware/
│   │   ├── handlers/
│   │   └── dto/
│   ├── domain/
│   │   ├── experiment.go
│   │   ├── hypothesis.go
│   │   ├── metric.go
│   │   ├── spend.go
│   │   ├── artifact.go
│   │   ├── decision.go
│   │   ├── score.go
│   │   └── history.go
│   ├── service/
│   │   ├── experiment.go
│   │   ├── portfolio.go
│   │   ├── scoring.go
│   │   ├── webhook.go
│   │   └── duplicate.go
│   ├── store/
│   │   ├── postgres/
│   │   └── migrations/
│   └── webhook/
│       ├── github.go
│       └── jira.go
├── go.mod
└── go.sum

frontend/
├── src/
│   ├── components/
│   │   ├── ExperimentForm/
│   │   ├── PortfolioTable/
│   │   ├── DecisionPanel/
│   │   ├── ScoreCard/
│   │   └── DashboardKPIs/
│   ├── pages/
│   │   ├── Portfolio.tsx
│   │   ├── ExperimentDetail.tsx
│   │   ├── NewExperiment.tsx
│   │   └── ReviewSummary.tsx
│   ├── services/
│   │   └── api.ts
│   ├── hooks/
│   └── types/
├── package.json
├── vite.config.ts
└── tsconfig.json

deploy/
├── Containerfile
├── kustomize/
│   ├── base/
│   └── overlays/
└── argocd/
    └── application.yaml
```

**Structure Decision**: Web application structure with separate backend (Go API) and frontend (React SPA). Deployment artifacts in `deploy/` for OpenShift + Argo CD. Domain logic isolated in `internal/domain/` with PostgreSQL persistence in `internal/store/`.
