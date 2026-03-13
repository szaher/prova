<!--
  Sync Impact Report
  ===========================================================================
  Version change: N/A (initial) -> 1.0.0
  Modified principles: N/A (initial ratification)
  Added sections:
    - Core Principles (5 principles)
    - Operating Model
    - Delivery & Quality Gates
    - Governance
  Removed sections: N/A
  Templates requiring updates:
    - .specify/templates/plan-template.md: ✅ no update needed
      (Constitution Check section is generic placeholder, filled per-feature)
    - .specify/templates/spec-template.md: ✅ no update needed
      (requirements structure compatible with constitution constraints)
    - .specify/templates/tasks-template.md: ✅ no update needed
      (phase structure supports constitution-driven task types)
    - .specify/templates/commands/*.md: ✅ no command files exist
  Follow-up TODOs: None
  ===========================================================================
-->

# AI Experiment Hub Constitution

## Core Principles

### I. Registry-First Portfolio

Every AI experiment MUST be registered in the Hub before material
implementation work begins. A valid registration MUST include, at
minimum: title, problem statement, team, owner, current status,
hypothesis, baseline metric, target metric, and intended review date.

No experiment may be presented as active, funded, or
leadership-visible unless it has a registry record. Duplicate or
overlapping experiments MUST be merged, linked, or explicitly
justified.

**Rationale**: The product exists to create a single comparable
portfolio of experiments. If work starts outside the registry, the
portfolio becomes incomplete, duplicate detection fails, and
leadership loses trust in the system.

### II. Evidence Before Advocacy

Every experiment MUST define a falsifiable hypothesis, success
criteria, failure criteria, and at least one measurable baseline
before it enters active execution. Each outcome review MUST record
current metric values, spend to date, linked evidence artifacts, and
a final decision of Stop, Continue, Standardize, or Productize.

Opinions, demos, and enthusiasm MAY support an experiment, but they
MUST NOT replace baseline and outcome evidence. Experiments without
measurable evidence MUST be surfaced as incomplete and MUST NOT be
represented as proven successes.

**Rationale**: The Hub is an operating system for disciplined
experimentation, not an idea board. The core value is comparable
evidence across experiments.

### III. Single Accountable Owner

Each experiment MUST have exactly one accountable owner at all times.
Teams, reviewers, and contributors MAY be many; accountability MAY
NOT be shared ambiguously. Ownership changes MUST be recorded in the
experiment history.

The owner is responsible for keeping the record current, validating
metrics, attaching artifacts, recording spend, and bringing the
experiment to a decision. Experiments without a named owner MUST be
flagged as at risk and MUST NOT remain in active status for more than
one review cycle.

**Rationale**: Experiments fail operationally when responsibility is
diffuse. A visible portfolio only works when every record has a clear
steward.

### IV. Lightweight by Default

The system MUST minimize ceremony. MVP workflows MUST prefer the
smallest set of required fields that still preserve comparability,
accountability, and evidence quality. New mandatory fields, approval
steps, or workflow states MUST be rejected unless they directly
improve portfolio visibility or decision quality.

Manual entry MUST be limited to information that cannot be inferred
from integrations or prior context. The default review cadence MUST
be periodic, not burdensome, and stale-record reminders MUST be
automated where possible.

**Rationale**: Adoption risk is higher than implementation risk. If
the Hub becomes administrative overhead, teams will bypass it and
the portfolio will decay.

### V. GitOps-Compatible, Secure-by-Default Delivery

The Hub MUST maintain a durable, auditable source of truth that is
compatible with GitOps operation. The implementation MAY use a
database, YAML-in-Git, or database-with-export-to-Git, but the
domain model and record history MUST remain portable, reviewable,
and exportable.

Sensitive prompt payloads, confidential dataset contents, secrets,
and unnecessary personal data MUST NOT be stored by default.
Role-based access controls MUST separate edit from view privileges.
All integrations MUST follow least-privilege access. Deployment and
configuration changes MUST be managed through the organization's
approved GitOps path.

**Rationale**: The product handles operational metadata about AI work
inside an enterprise context. It must be easy to govern, easy to
audit, and difficult to misuse.

## Operating Model

The AI Experiment Hub is an internal experiment control plane for AI
initiatives. Its primary job is to make experiments visible,
comparable, and reviewable in one place.

### Canonical Domain Entities (MVP)

- **Experiment**
- **Hypothesis**
- **Metric**
- **Artifact**
- **Decision**
- **Spend Record**

### MVP Experiment Record Requirements

An MVP-complete experiment record MUST support:

- Intake metadata
- Scoring rubric
- Owner assignment
- Baseline and target metrics
- Current status
- Spend tracking
- Linked artifacts
- Decision outcome
- Timestamps for creation, update, and review

### Portfolio Questions

The product MUST optimize for the following portfolio questions:

1. What experiments exist?
2. Who owns each experiment?
3. What is each experiment trying to prove?
4. What evidence exists so far?
5. What has been spent?
6. What decision is due or has been made?

### MVP Exclusions

The MVP MUST exclude functionality that weakens adoption or delays
portfolio visibility, including but not limited to:

- Heavyweight workflow engines
- Prompt storage
- Advanced ROI modeling
- Complex multi-step approval flows

## Delivery & Quality Gates

All specifications, plans, and tasks derived from this constitution
MUST preserve the following delivery rules:

- Any feature affecting experiment creation or status management MUST
  preserve **Registry-First Portfolio**.
- Any feature affecting metrics, artifacts, dashboards, or review
  flows MUST preserve **Evidence Before Advocacy**.
- Any feature affecting ownership, assignment, notifications, or
  stale records MUST preserve **Single Accountable Owner**.
- Any feature that adds new form fields, states, or approvals MUST
  justify why it does not violate **Lightweight by Default**.
- Any feature involving storage, APIs, exports, or integrations MUST
  preserve **GitOps-Compatible, Secure-by-Default Delivery**.

### Minimum MVP Acceptance Criteria

- An experiment can be created with the required minimum metadata
- An owner can be assigned and changed with audit history
- Baseline and target metrics can be recorded
- Spend can be recorded against the experiment
- Artifacts can be linked without storing sensitive payloads by
  default
- A decision can be recorded as Stop, Continue, Standardize, or
  Productize
- Leadership can view a one-page portfolio summary
- Stale or incomplete experiments can be identified

### Minimum Dashboard KPIs (MVP)

- Total experiments
- Active experiments
- Experiments missing baseline
- Experiments missing owner
- Total recorded spend
- Decision breakdown
- Average or median cycle time (where available)

### Plan and Task Requirements

Every plan MUST include a constitution check section that explicitly
confirms alignment with all five principles. Every task list MUST
include work for data model integrity, access control, auditability,
and dashboard visibility where relevant.

## Governance

This constitution is the highest-priority project rule set for the
AI Experiment Hub. When specifications, implementation shortcuts, or
stakeholder requests conflict with it, this constitution takes
precedence unless formally amended.

### Amendment Policy

- **PATCH version**: Wording clarifications, examples, typo fixes,
  and non-semantic refinements.
- **MINOR version**: New principle, new governance section, or
  materially expanded mandatory guidance.
- **MAJOR version**: Removal, redefinition, or weakening of an
  existing principle or governance rule.

Amendments MUST be proposed in writing, reviewed by the product owner
and technical owner, and approved before dependent templates and
implementation plans are updated. Any amendment MUST include a
sync-impact review covering plan, spec, tasks, and command templates.

### Compliance Review Expectations

- Every new spec MUST reference this constitution.
- Every implementation plan MUST include a constitution alignment
  check.
- Every monthly portfolio review MUST surface records violating core
  principles.
- Any exception to a principle MUST be time-bounded, explicitly
  documented, and approved by named owners.

### Enforcement Guidance

- Experiments without owner, baseline, or hypothesis MUST be marked
  incomplete.
- Incomplete experiments MUST remain visible; they MUST NOT be
  silently excluded.
- Sensitive data found in default experiment records MUST be removed
  and the storage path corrected.
- Duplicate experiments MUST be linked, merged, or explicitly
  justified during review.

**Version**: 1.0.0 | **Ratified**: 2026-03-13 | **Last Amended**: 2026-03-13
