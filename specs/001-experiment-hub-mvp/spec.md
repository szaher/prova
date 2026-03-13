# Feature Specification: AI Experiment Hub MVP

**Feature Branch**: `001-experiment-hub-mvp`
**Created**: 2026-03-13
**Status**: Draft
**Input**: User description: "Build an MVP for an AI Experiment Hub that captures ideas, assigns owners, tracks cost and outcomes, and makes experiments comparable across the organization."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Register a new AI experiment (Priority: P1)

A team lead or experiment sponsor can register a new AI experiment in a shared hub so the organization has a complete and current record of proposed and active experiments.

**Why this priority**: Without a consistent intake path, experiments remain fragmented across documents, chats, and spreadsheets, making portfolio visibility and coordination impossible.

**Independent Test**: A user can create a new experiment record with the required fields, submit it, and confirm that it appears in the shared portfolio view with an owner, hypothesis, and baseline metric.

**Acceptance Scenarios**:

1. **Given** a user wants to start a new AI experiment, **When** they submit the required intake details (title, problem statement, hypothesis, owner, baseline metric, target metric), **Then** the system creates a new experiment record with a unique identifier and visible status.
2. **Given** a user submits an experiment without a named owner, hypothesis, or baseline metric, **When** they attempt to save it as ready for review, **Then** the system prevents completion and explains what is missing.
3. **Given** an experiment is similar to one already logged, **When** the user enters its title and problem statement, **Then** the system highlights possible duplicates before final submission.

---

### User Story 2 - Compare experiments in one portfolio view (Priority: P1)

A leadership reviewer or portfolio manager can view all AI experiments in one place and compare them by status, owner, score, spend, and evidence completeness.

**Why this priority**: The main value of the hub is making experiments comparable so leadership can review the portfolio quickly and make consistent decisions.

**Independent Test**: A reviewer can open the portfolio view and identify all experiments, filter them, and understand which are active, incomplete, duplicated, or ready for review.

**Acceptance Scenarios**:

1. **Given** multiple experiments exist in the system, **When** a reviewer opens the portfolio view, **Then** they can see each experiment's title, owner, status, score, spend, and latest decision state.
2. **Given** a reviewer wants to focus on a subset of experiments, **When** they filter by team, owner, status, or review state, **Then** the portfolio updates to show only matching experiments.
3. **Given** some experiments are incomplete, **When** the reviewer views the portfolio, **Then** those experiments are clearly flagged as missing critical information such as baseline metrics, owner, or review outcome.

---

### User Story 3 - Review evidence and record a decision (Priority: P2)

An experiment owner or reviewer can update outcomes, attach supporting evidence, and record a formal decision so the organization knows whether to stop, continue, standardize, or productize the experiment.

**Why this priority**: The hub must not only collect ideas, but also support disciplined review and outcome tracking.

**Independent Test**: A user can open an existing experiment, update current metric values and spend, attach evidence links, record a decision, and see that decision reflected in the portfolio.

**Acceptance Scenarios**:

1. **Given** an active experiment has produced results, **When** the owner updates the current metrics and supporting evidence, **Then** the experiment record reflects the latest measured progress against baseline and target.
2. **Given** a reviewer completes a portfolio review, **When** they record a decision (Stop, Continue, Standardize, or Productize) and rationale, **Then** the experiment status and decision history are updated and visible to authorized viewers.
3. **Given** leadership needs a monthly review summary, **When** a user generates the review output, **Then** the system produces a one-page summary of portfolio status, key outcomes, and outstanding issues.

---

### User Story 4 - Keep accountability current (Priority: P2)

A portfolio manager can assign or reassign ownership so every experiment has one accountable owner throughout its lifecycle.

**Why this priority**: Experiments lose momentum when responsibility is unclear, so ownership must remain explicit and visible.

**Independent Test**: A user can assign an owner to an experiment, change that owner later, and verify that the current owner and ownership history are retained.

**Acceptance Scenarios**:

1. **Given** a new experiment is created, **When** an owner is assigned, **Then** the owner is displayed as the accountable party for that experiment.
2. **Given** ownership changes during the experiment lifecycle, **When** a portfolio manager updates the owner, **Then** the current owner is updated and the change is recorded in history.
3. **Given** an experiment has no current owner, **When** it appears in portfolio review, **Then** it is flagged as at risk.

---

### Edge Cases

- What happens when two teams submit experiments with similar titles but different hypotheses? The system highlights both as potential duplicates and requires the submitter to confirm the new experiment is distinct or link it to the existing one.
- What happens when an experiment has spend recorded but no measurable baseline? The experiment is flagged as incomplete in the portfolio view and cannot be marked ready for review.
- How does the system handle an experiment that is closed without a final decision? Closure requires a final decision or an explicit closure rationale; the system prevents silent closure.
- How does the system handle an owner leaving the organization or becoming unavailable? The experiment is flagged as at risk with a missing-owner indicator; portfolio managers are prompted to reassign.
- What happens when a reviewer attempts to record a decision without supporting rationale or evidence? The system requires a rationale before saving a decision; decisions without rationale are rejected.
- How does the system handle experiments that remain unchanged beyond the expected review cycle? Stale experiments are automatically flagged in the portfolio view based on last-updated timestamp versus review cadence.
- What happens when a user tries to standardize or productize an experiment that has not met its success criteria? The system allows the decision but displays a warning that success criteria have not been met, requiring the reviewer to acknowledge the gap in the rationale.
- What happens when an inbound webhook payload references an experiment that does not exist or a field mapping that is not configured? The system logs the unmatched event for Admin review and does not create or modify any experiment record.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST allow authorized users to create a new AI experiment record.
- **FR-002**: The system MUST require each experiment to include a title, problem statement, team, hypothesis, accountable owner, current status, intended review date, at least one baseline metric, and at least one target metric before it can be marked ready for review.
- **FR-003**: The system MUST assign a unique identifier to each experiment.
- **FR-004**: The system MUST allow users to record and update experiment status throughout its lifecycle (proposed, active, paused, under-review, closed). Valid transitions: proposed > active > under-review > closed. Paused is allowed from active or under-review. Reopening a closed experiment (closed > proposed) MUST require a recorded rationale. All other transitions are invalid.
- **FR-005**: The system MUST allow exactly one current accountable owner to be assigned to each experiment at any time.
- **FR-006**: The system MUST retain a history of ownership changes, status changes, and decision updates for each experiment.
- **FR-007**: The system MUST allow users to record a hypothesis, success criteria, and failure criteria for each experiment.
- **FR-008**: The system MUST allow users to capture one or more measurable metrics for each experiment, including baseline value, current value, target value, unit, and measurement description.
- **FR-009**: The system MUST allow users to record experiment spend and update that spend over time.
- **FR-010**: The system MUST allow users to link supporting artifacts (documents, demos, repositories, dashboards, reports) to an experiment record without storing sensitive payloads by default.
- **FR-011**: The system MUST provide a scoring mechanism with five dimensions (Impact, Feasibility, Evidence Strength, Strategic Alignment, Cost Efficiency), each scored 1-5, producing a weighted composite score. Dimension weights MUST be configurable by Admins.
- **FR-012**: The system MUST provide a portfolio view showing all experiments with their key comparative fields: owner, status, score, spend, evidence completeness, and latest decision state.
- **FR-013**: The system MUST allow users to filter and sort the portfolio by at least team, owner, status, and review state.
- **FR-014**: The system MUST flag incomplete experiments that are missing critical fields required for review.
- **FR-015**: The system MUST help users identify possible duplicate experiments during intake or review.
- **FR-016**: The system MUST allow reviewers to record one of the following decisions for an experiment: Stop, Continue, Standardize, or Productize.
- **FR-017**: The system MUST require a rationale when a reviewer records a formal decision.
- **FR-018**: The system MUST retain a decision history for each experiment.
- **FR-019**: The system MUST identify experiments that have not been updated within the expected review period and flag them as stale.
- **FR-020**: The system MUST provide a monthly portfolio review output that summarizes experiment counts, active work, spend, missing baselines, missing owners, and decision outcomes.
- **FR-021**: The system MUST make incomplete or at-risk experiments visible in the portfolio rather than excluding them from reporting.
- **FR-022**: The system MUST enforce three user roles: Admin (manage users, configure scoring rubric), Editor (create/update experiments, record decisions), and Viewer (read-only portfolio and experiment access). Admins inherit all Editor permissions. Editors inherit all Viewer permissions.
- **FR-023**: The system MUST avoid requiring users to store sensitive prompt content or confidential source material as part of the default experiment record.
- **FR-024**: The system MUST support closure of an experiment only after a final decision or explicit closure rationale is recorded.
- **FR-025**: The system MUST preserve experiment records after closure so the organization can review historical outcomes and avoid repeating failed work.
- **FR-026**: The system MUST accept inbound webhooks from GitHub and Jira to automatically update experiment status and metrics when linked external events occur (e.g., PR merged, Jira ticket status changed).
- **FR-027**: The system MUST allow an Editor or Admin to configure a webhook mapping that links an external event source (GitHub repository or Jira project) to a specific experiment and defines which fields are updated.
- **FR-028**: The system MUST log all webhook-triggered updates in the experiment history alongside manually recorded changes.

### Assumptions

- The primary users are experiment submitters, experiment owners, portfolio managers, and leadership reviewers.
- The MVP is intended for internal organizational use within one enterprise.
- A lightweight intake and review process is preferred over a highly customized approval workflow.
- The system's primary purpose is portfolio visibility and evidence discipline, not storage of sensitive model inputs or proprietary datasets.
- Reviewers need a one-page summary suitable for recurring leadership review.
- The scoring rubric uses five weighted dimensions (Impact, Feasibility, Evidence Strength, Strategic Alignment, Cost Efficiency), each scored 1-5. Admins can adjust dimension weights; default weights are equal.
- The expected review cycle is monthly; stale-record detection uses 30 days since last update as the default threshold.
- User identity and authentication are provided by the organization's existing identity provider; the system does not manage credentials directly.
- MVP scale target: up to 200 experiments and up to 100 concurrent users. Duplicate detection and portfolio filtering MUST perform acceptably at this scale.
- MVP includes inbound webhook integrations with GitHub and Jira for automatic status and metric updates. Outbound notifications (Slack/Teams) and other integrations are deferred to post-MVP.

### Key Entities

- **Experiment**: A record of a proposed, active, paused, under-review, or closed AI initiative, including its title, problem statement, owner, status, score, team, and review state.
- **Hypothesis**: A falsifiable statement describing what the experiment is expected to prove, along with its success and failure criteria.
- **Metric**: A measurable indicator used to assess progress or outcome, including baseline value, target value, current value, unit, and measurement method.
- **Spend Record**: A tracked amount of cost associated with an experiment over time, including amount, date, and description.
- **Artifact**: A linked piece of supporting evidence (document, report, repository, dashboard, demo) referenced by URL or identifier without storing sensitive content by default.
- **Decision**: A formal review outcome for an experiment, including decision type (Stop, Continue, Standardize, Productize), rationale, reviewer, and date.
- **Owner**: The single accountable person responsible for maintaining and progressing an experiment record.
- **Score**: A composite assessment across five dimensions (Impact, Feasibility, Evidence Strength, Strategic Alignment, Cost Efficiency), each rated 1-5 with Admin-configurable weights, used to prioritize and compare experiments across the portfolio.

## Clarifications

### Session 2026-03-13

- Q: What are the valid experiment lifecycle state transitions? → A: Linear with exceptions: proposed > active > under-review > closed, with paused allowed from active or under-review, and reopen (closed > proposed) requiring rationale.
- Q: What user roles and permission boundaries does the system enforce? → A: Three roles: Admin (manage users, configure rubric), Editor (create/update experiments, record decisions), Viewer (read-only). Permissions are hierarchical.
- Q: What are the scoring rubric dimensions and scale? → A: Five dimensions (Impact, Feasibility, Evidence Strength, Strategic Alignment, Cost Efficiency), each scored 1-5, with Admin-configurable weights.
- Q: What is the expected MVP scale for experiments and users? → A: Medium: up to 200 experiments, up to 100 concurrent users.
- Q: Does the MVP include external integrations or is it standalone? → A: Webhook MVP: includes inbound webhooks from GitHub and Jira to auto-update experiment status and metrics. Outbound notifications deferred.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of newly initiated AI experiments are logged in the hub before they are presented as active work.
- **SC-002**: Leadership can review the current AI experiment portfolio in a single page without consulting multiple systems.
- **SC-003**: Fewer than 10% of logged experiments are later identified as avoidable duplicates.
- **SC-004**: At least 3 experiments have complete baselines, outcome evidence, and formal decisions recorded within the first 60 days of MVP use.
- **SC-005**: At least 90% of active experiments have a named owner, hypothesis, and baseline metric recorded at the time of review.
- **SC-006**: Reviewers can identify incomplete or stale experiments in under 2 minutes from the portfolio view.
- **SC-007**: At least 80% of portfolio review decisions are recorded directly in the hub rather than in external documents or meetings only.
- **SC-008**: The monthly review output can be generated without manual consolidation from multiple sources.
