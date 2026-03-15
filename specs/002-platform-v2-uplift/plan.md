# Implementation Plan: Platform V2 Uplift

**Branch**: `002-platform-v2-uplift` | **Date**: 2026-03-14 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/002-platform-v2-uplift/spec.md`

## Summary

Uplift the AI Experiment Hub from its MVP state to a production-quality platform. This includes: fixing the broken user management system with a persistent user store, modernizing the frontend with a component library (Ant Design), adding experiment comments and a unified activity feed, implementing outbound Slack and email notifications with async delivery, adding experiment MVP scope definitions, and introducing structured business intelligence frameworks (TAM/SAM/SOM, GTM canvas, ROI projections, competitive analysis, risk matrix). Also includes README documentation and backend test coverage for core business logic.

## Technical Context

**Language/Version**: Go 1.22+ (backend API), TypeScript 5.x (frontend)
**Primary Dependencies**: Go chi router, pgx (PostgreSQL driver), golang-migrate, React 18, Vite, TanStack Query, Ant Design 5.x (component library), slack-go (Slack API), Go net/smtp + html/template (email)
**Storage**: PostgreSQL 16
**Testing**: Go testing + testify (backend), Vitest + React Testing Library (frontend)
**Target Platform**: Linux containers on OpenShift, GitOps-managed via Argo CD
**Project Type**: Web application (API + SPA frontend)
**Performance Goals**: <500ms p95 API response at 100 concurrent users; comments appear in feed <2s; notifications delivered <5min async
**Constraints**: OpenShift-hosted, RBAC via OIDC, no sensitive payload storage, async notification delivery, single base currency for financials
**Scale/Scope**: Up to 500 experiments, 200 concurrent users, 50 comments per experiment, 10 MVP feature items per experiment

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | Evidence |
|-----------|--------|----------|
| I. Registry-First Portfolio | PASS | No changes to experiment creation requirements. MVP definition (US5) and business analysis (US6) are optional enrichments that do not alter minimum registration fields. |
| II. Evidence Before Advocacy | PASS | Comments (US3) add human context but do not replace measurable evidence. Business analysis frameworks (US6) add structured evidence types (market data, ROI projections) reinforcing this principle. |
| III. Single Accountable Owner | PASS | Persistent user store (US1) strengthens owner tracking with real user identities. Notifications (US4) ensure owners receive stale reminders. FR-005 handles deactivated users. |
| IV. Lightweight by Default | REVIEW | Business analysis (US6) adds significant optional form fields. **Justification**: All business analysis sections are explicitly optional enrichments — experiments remain valid without them. No new mandatory fields added. MVP definition (US5) is also optional. The component library (Ant Design) reduces implementation effort, not user effort. |
| V. GitOps-Compatible, Secure-by-Default | PASS | Slack bot tokens and SMTP credentials stored as Kubernetes secrets, not in the database. Notification preferences store only event type flags, no sensitive data. User records store only OIDC-provided identity data. All new data remains exportable. |

**IV. Lightweight by Default** requires justification: Business analysis and MVP definition add many new form fields (FR-027 through FR-039). This is acceptable because:
- All sections are optional — no experiment is required to have them
- They serve the portfolio comparison goal (FR-038) without burdening experiment creation
- No new mandatory fields are added to experiment registration
- The component library provides pre-built, low-friction UI components

**MVP Exclusion — "Advanced ROI modeling"**: The constitution excludes "advanced ROI modeling" from MVP scope. The ROI projection section (FR-035) is a simple data-entry form for recording projected costs, benefits, payback period, and NPV — not a modeling engine. It does not include scenario analysis, sensitivity analysis, Monte Carlo simulation, or automated financial modeling. This is ROI data capture, not advanced ROI modeling, and therefore does not conflict with the exclusion.

No violations. Complexity tracking not needed.

## Project Structure

### Documentation (this feature)

```text
specs/002-platform-v2-uplift/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
│   ├── users.md
│   ├── comments.md
│   ├── notifications.md
│   ├── mvp-definition.md
│   └── business-analysis.md
└── tasks.md             # Phase 2 output (/speckit.tasks command)
```

### Source Code (repository root)

```text
backend/
├── cmd/
│   └── server/
│       └── main.go              # Updated: user store init, notification worker, digest scheduler
├── internal/
│   ├── api/
│   │   ├── router.go            # Updated: new routes for comments, notifications, MVP, business analysis
│   │   ├── middleware/
│   │   │   ├── auth.go          # Updated: auto-register users on first login
│   │   │   └── devauth.go       # Updated: create dev user in user store
│   │   ├── handlers/
│   │   │   ├── admin.go         # Updated: real user store, role update fix
│   │   │   ├── comment.go       # NEW: comment CRUD
│   │   │   ├── notification.go  # NEW: notification preferences, Slack config
│   │   │   ├── mvp.go           # NEW: MVP feature item CRUD
│   │   │   └── business.go      # NEW: market analysis, GTM, ROI, competitive, risk
│   │   └── dto/
│   │       ├── comment.go       # NEW
│   │       ├── notification.go  # NEW
│   │       ├── mvp.go           # NEW
│   │       └── business.go      # NEW
│   ├── domain/
│   │   ├── user.go              # Updated: add email, active status, last_login
│   │   ├── comment.go           # NEW: Comment entity
│   │   ├── notification.go      # NEW: NotificationPreference, ChannelConfig entities
│   │   ├── mvp.go               # NEW: MVPFeatureItem entity
│   │   ├── market_analysis.go   # NEW: MarketAnalysis entity
│   │   ├── gtm_strategy.go      # NEW: GTMStrategy entity
│   │   ├── roi_projection.go    # NEW: ROIProjection entity
│   │   ├── competitive.go       # NEW: CompetitiveEntry entity
│   │   └── risk.go              # NEW: RiskEntry entity
│   ├── service/
│   │   ├── user.go              # NEW: user CRUD, auto-register, search
│   │   ├── comment.go           # NEW: comment service with history integration
│   │   ├── notification.go      # NEW: notification dispatcher, preference management
│   │   ├── slack.go             # NEW: Slack message sender
│   │   ├── email.go             # NEW: email sender with templates
│   │   ├── digest.go            # NEW: weekly digest builder and scheduler
│   │   ├── mvp.go               # NEW: MVP feature item management
│   │   └── business.go          # NEW: business analysis aggregation
│   ├── store/
│   │   ├── postgres/
│   │   │   ├── user.go          # NEW: user persistence
│   │   │   ├── comment.go       # NEW: comment persistence
│   │   │   ├── notification.go  # NEW: notification preference persistence
│   │   │   ├── mvp.go           # NEW: MVP feature item persistence
│   │   │   ├── market.go        # NEW: market analysis persistence
│   │   │   ├── gtm.go           # NEW: GTM strategy persistence
│   │   │   ├── roi.go           # NEW: ROI projection persistence
│   │   │   ├── competitive.go   # NEW: competitive entry persistence
│   │   │   └── risk.go          # NEW: risk entry persistence
│   │   └── migrations/
│   │       ├── 002_users_table.up.sql
│   │       ├── 002_users_table.down.sql
│   │       ├── 003_comments.up.sql
│   │       ├── 003_comments.down.sql
│   │       ├── 004_notifications.up.sql
│   │       ├── 004_notifications.down.sql
│   │       ├── 005_mvp_items.up.sql
│   │       ├── 005_mvp_items.down.sql
│   │       ├── 006_business_analysis.up.sql
│   │       └── 006_business_analysis.down.sql
│   └── worker/
│       ├── notification.go      # NEW: async notification worker with retry
│       └── digest.go            # NEW: weekly digest scheduler
├── internal/test/               # NEW: test support utilities
│   └── testdb.go                # NEW: test database helper
├── go.mod
└── go.sum

frontend/
├── src/
│   ├── components/
│   │   ├── ExperimentForm/      # Updated: Ant Design migration
│   │   ├── PortfolioTable/      # Updated: Ant Design Table, MVP/ROI columns
│   │   ├── DecisionPanel/       # Updated: Ant Design migration
│   │   ├── ScoreCard/           # Updated: Ant Design migration
│   │   ├── DashboardKPIs/       # Updated: Ant Design Statistic cards
│   │   ├── NavBar/              # Updated: Ant Design Layout.Header + Menu
│   │   ├── ActivityFeed/        # NEW: unified timeline with comments
│   │   ├── CommentBox/          # NEW: comment input with threading
│   │   ├── NotificationPrefs/   # NEW: notification preference panel
│   │   ├── MVPDefinition/       # NEW: MVP feature item list with progress
│   │   ├── MarketAnalysis/      # NEW: TAM/SAM/SOM form
│   │   ├── GTMCanvas/           # NEW: GTM strategy form
│   │   ├── ROIProjection/       # NEW: cost/benefit/NPV form
│   │   ├── CompetitiveMatrix/   # NEW: competitor comparison grid
│   │   ├── RiskMatrix/          # NEW: risk assessment matrix
│   │   └── UserManagement/      # NEW: admin user list + role editor
│   ├── pages/
│   │   ├── Portfolio.tsx         # Updated: Ant Design, MVP/ROI columns
│   │   ├── ExperimentDetail.tsx  # Updated: Ant Design, new sections
│   │   ├── NewExperiment.tsx     # Updated: Ant Design form
│   │   ├── ReviewSummary.tsx     # Updated: Ant Design
│   │   ├── AdminUsers.tsx        # NEW: user management page
│   │   └── NotificationSettings.tsx # NEW: user notification preferences
│   ├── services/
│   │   └── api.ts               # Updated: new endpoints
│   ├── hooks/
│   │   └── useAuth.ts           # Updated: user auto-registration awareness
│   ├── types/
│   │   └── index.ts             # Updated: new entity types
│   └── theme/
│       └── antd-theme.ts        # NEW: Ant Design theme customization
├── package.json                  # Updated: add antd, @ant-design/icons
├── vite.config.ts
└── tsconfig.json

deploy/
├── Containerfile                 # Updated: if needed for new deps
├── docker-compose/
│   ├── docker-compose.yaml       # Updated: env vars for Slack/SMTP
│   └── .env.example              # Updated: new env vars
├── kustomize/
│   ├── base/                     # Updated: new secret refs
│   └── overlays/
└── argocd/
    └── application.yaml

README.md                         # NEW: project documentation
```

**Structure Decision**: Extends the existing web application structure from feature 001. New domain entities, stores, services, and handlers follow the established patterns. The `worker/` package is new for async notification processing. Frontend adds new components and pages following existing conventions, with Ant Design replacing inline styles across all existing components.

## Complexity Tracking

No constitution violations requiring justification beyond the Lightweight by Default review above.
