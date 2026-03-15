# Feature Specification: Innovation Pipeline & Ideation System

**Feature Branch**: `003-innovation-pipeline-ideation`
**Created**: 2026-03-14
**Status**: Draft
**Input**: User description: "The AI hub is an innovation system with four pillars: P1 (Ideation), P2 (Hypothesis Validation), P3 (MVP), P4 (Productization). We need to model that and enable users to suggest ideas and vote on ideas and top ranking ideas are selected or senior leadership can suggest an idea to proceed with."

## Context

The AI Experiment Hub currently manages experiments from creation through decision (Stop/Continue/Standardize/Productize), but lacks a structured innovation pipeline that models how ideas originate, get validated, and progress through maturity stages. This feature introduces a four-pillar innovation lifecycle and a collaborative ideation system where any user can propose ideas, the organization can vote to surface the best ones, and leadership can champion ideas directly into the pipeline.

## User Scenarios & Testing

### User Story 1 - Submit and Browse Ideas (Priority: P1)

Any authenticated user can submit an idea to the innovation pipeline. Ideas capture a title, problem description, proposed approach, expected impact, and the submitter's identity. All users can browse the idea backlog, filter by category or status, and see which ideas are trending.

**Why this priority**: Without idea submission and browsing, the entire innovation pipeline has no input. This is the foundational capability that everything else builds on.

**Independent Test**: Can be fully tested by submitting 5+ ideas from different users and verifying they appear in the browsable idea list with correct metadata. Delivers immediate value as a visible idea backlog.

**Acceptance Scenarios**:

1. **Given** an authenticated user on the ideas page, **When** they fill out the idea submission form with title, problem description, proposed approach, expected impact, and category, **Then** the idea is created with status "submitted" and appears in the idea list.
2. **Given** a list of 20+ submitted ideas, **When** a user filters by category "cost reduction", **Then** only ideas tagged with that category are displayed.
3. **Given** a submitted idea, **When** any user views the idea detail page, **Then** they see the full description, submitter name, submission date, vote count, current pipeline stage, and any comments.
4. **Given** an idea submission form, **When** the user submits without a title or problem description, **Then** the system rejects the submission with a clear validation message.

---

### User Story 2 - Vote on Ideas (Priority: P2)

Authenticated users can upvote ideas they believe are worth pursuing. Each user gets one vote per idea. The idea list can be sorted by vote count to surface the most popular ideas. Vote counts are visible on the idea list and detail views.

**Why this priority**: Voting is the democratic mechanism that surfaces the best ideas from the organization. Without it, there is no way to prioritize ideas beyond manual curation.

**Independent Test**: Can be tested by having multiple users vote on different ideas and verifying the vote-sorted list correctly ranks ideas by popularity. Delivers value as a prioritization signal.

**Acceptance Scenarios**:

1. **Given** a submitted idea the user has not voted on, **When** they click the upvote button, **Then** the vote count increments by 1 and the button state changes to indicate the user has voted.
2. **Given** a submitted idea the user has already voted on, **When** they click the upvote button again, **Then** their vote is removed (toggle behavior) and the count decrements by 1.
3. **Given** 10 ideas with varying vote counts, **When** a user sorts the idea list by "Most Voted", **Then** ideas are displayed in descending order of vote count.
4. **Given** an idea, **When** viewed by any user, **Then** the total vote count is visible without revealing individual voter identities.

---

### User Story 3 - Innovation Pipeline Stages (Priority: P3)

Ideas progress through four defined pipeline stages: P1 Ideation, P2 Hypothesis Validation, P3 MVP, and P4 Productization. Each stage has entry criteria and expected outputs. Users with editor or admin roles can advance an idea to the next stage or return it to a previous stage with a rationale. When an idea advances from P1 to P2, it becomes a formal experiment in the existing experiment management system.

**Why this priority**: The pipeline stages give structure to the innovation process and connect ideation to the existing experiment lifecycle. This is where ideas become actionable experiments.

**Independent Test**: Can be tested by creating an idea, advancing it through all four stages, and verifying stage transitions are recorded with timestamps and rationale. The P1-to-P2 transition can be verified by checking that an experiment record is created.

**Acceptance Scenarios**:

1. **Given** an idea in P1 (Ideation) with at least 5 votes, **When** an editor or admin advances it to P2 (Hypothesis Validation) with a rationale, **Then** the idea's stage updates to P2, a stage transition is recorded in history, and a corresponding experiment record is created in the experiment system.
2. **Given** an idea in P2, **When** an editor sends it back to P1 with rationale "needs more research", **Then** the idea reverts to P1 and the regression is recorded with the rationale.
3. **Given** an idea in any stage, **When** viewed on the detail page, **Then** a visual pipeline indicator shows the current stage highlighted among all four stages.
4. **Given** the portfolio dashboard, **When** a user views the pipeline overview, **Then** they see a count of ideas in each stage (P1, P2, P3, P4) and can click into each stage to see the ideas within it.

---

### User Story 4 - Leadership Fast-Track (Priority: P4)

Senior leadership (admin role) can bypass the voting process and directly promote an idea to any pipeline stage. This allows strategic initiatives to enter the pipeline without waiting for organic community support. Fast-tracked ideas are visually distinguished from community-voted ones.

**Why this priority**: Strategic alignment requires leadership to inject top-down priorities alongside bottom-up innovation. This ensures the pipeline serves both democratic and strategic needs.

**Independent Test**: Can be tested by an admin creating an idea and immediately fast-tracking it to P2, verifying it appears with a "leadership-sponsored" indicator and has an experiment created.

**Acceptance Scenarios**:

1. **Given** an admin user viewing any idea (including newly created ones), **When** they select "Fast-Track" and choose a target stage (P2, P3, or P4), **Then** the idea advances directly to that stage with a "leadership-sponsored" badge and the action is recorded in history.
2. **Given** an admin user, **When** they create a new idea and fast-track it in a single flow, **Then** the idea is created and placed directly at the chosen stage without requiring votes.
3. **Given** a fast-tracked idea, **When** viewed in the idea list, **Then** it displays a distinct visual indicator (badge or icon) showing it was leadership-sponsored rather than community-voted.

---

### User Story 5 - Idea Comments and Discussion (Priority: P5)

Users can comment on ideas to discuss feasibility, suggest refinements, or express concerns. Comments support threading (replies). This fosters collaborative refinement of ideas before they advance through the pipeline.

**Why this priority**: Discussion improves idea quality and builds consensus. Lower priority because the core pipeline works without it, but it significantly improves the decision-making process.

**Independent Test**: Can be tested by adding comments and replies to an idea and verifying the threaded discussion renders correctly on the idea detail page.

**Acceptance Scenarios**:

1. **Given** an idea detail page, **When** a user writes a comment and submits, **Then** the comment appears in the discussion thread with the author's name and timestamp.
2. **Given** an existing comment on an idea, **When** a user replies to it, **Then** the reply appears nested under the parent comment.
3. **Given** an idea with 10+ comments, **When** the discussion is viewed, **Then** comments are displayed in chronological order with replies threaded under their parent.

---

### Edge Cases

- What happens when a user tries to vote on their own idea? They are allowed to — self-voting is permitted to keep the interaction simple.
- What happens when an idea is advanced to P2 but experiment creation fails? The stage transition is rolled back and the user is notified with a clear error message.
- What happens when an idea in P3 or P4 is sent back to P1? All stage transitions are allowed in reverse, but each regression requires a rationale. The linked experiment (if any) remains in the system but is not deleted.
- What happens when an idea is deleted? Ideas cannot be deleted, only archived. Archived ideas are hidden from the default view but remain accessible via a filter.
- What happens when two ideas are near-duplicates? The system reuses the existing experiment duplicate detection to warn submitters of similar ideas during submission.
- How are categories managed? The system ships with a default set of categories (cost reduction, revenue growth, customer experience, operational efficiency, compliance, research). Admins can add or rename categories.

## Requirements

### Functional Requirements

**Idea Management**
- **FR-001**: System MUST allow any authenticated user to submit an idea with title, problem description, proposed approach, expected impact, and category.
- **FR-002**: System MUST assign each new idea a status of "submitted" and a pipeline stage of P1 (Ideation).
- **FR-003**: System MUST display a browsable list of all non-archived ideas with title, submitter, vote count, pipeline stage, and submission date.
- **FR-004**: System MUST support filtering ideas by category, pipeline stage, and status.
- **FR-005**: System MUST support sorting ideas by vote count, submission date, and recently updated.
- **FR-006**: System MUST validate that title (required, max 255 characters) and problem description (required) are provided on submission.
- **FR-007**: System MUST check for similar existing ideas during submission using text similarity and warn the submitter if potential duplicates are found.
- **FR-031**: System MUST allow the idea submitter, editors, and admins to edit an idea's title, problem description, proposed approach, expected impact, and category while the idea is in P1 (Ideation) stage.
- **FR-032**: System MUST prevent editing of ideas that have advanced beyond P1 stage (P2, P3, or P4).

**Voting**
- **FR-008**: System MUST allow any authenticated user to upvote an idea (one vote per user per idea).
- **FR-009**: System MUST allow users to remove their vote (toggle behavior).
- **FR-010**: System MUST display the total vote count on idea list and detail views.
- **FR-011**: System MUST NOT reveal individual voter identities — only the aggregate count is visible.

**Pipeline Stages**
- **FR-012**: System MUST model four pipeline stages: P1 (Ideation), P2 (Hypothesis Validation), P3 (MVP), P4 (Productization).
- **FR-013**: System MUST allow editors and admins to advance an idea to the next pipeline stage with a required rationale.
- **FR-014**: System MUST allow editors and admins to regress an idea to any previous stage with a required rationale.
- **FR-015**: System MUST record all stage transitions with timestamp, actor, source stage, target stage, and rationale.
- **FR-016**: System MUST create a corresponding experiment record when an idea advances from P1 to P2, pre-populating the experiment with the idea's title, problem description, and submitter as owner.
- **FR-017**: System MUST maintain a bidirectional link between an idea and its associated experiment (if one exists).
- **FR-018**: System MUST display a visual pipeline indicator on each idea showing its current stage among all four stages.

**Leadership Fast-Track**
- **FR-019**: System MUST allow admin users to fast-track any idea directly to any pipeline stage (P2, P3, or P4) without requiring votes.
- **FR-020**: System MUST mark fast-tracked ideas with a "leadership-sponsored" indicator visible in list and detail views.
- **FR-021**: System MUST allow admins to create and fast-track an idea in a single workflow.
- **FR-022**: System MUST record fast-track actions in the idea history with the admin's identity and rationale.

**Discussion**
- **FR-023**: System MUST allow authenticated users to comment on ideas.
- **FR-024**: System MUST support threaded replies (one level of nesting).
- **FR-025**: System MUST display comments in chronological order with replies nested under their parent.

**Portfolio & Dashboard**
- **FR-026**: System MUST display a pipeline overview on the dashboard showing the count of ideas in each stage (P1, P2, P3, P4).
- **FR-027**: System MUST allow users to click a pipeline stage on the dashboard to see the ideas within that stage.

**Administration**
- **FR-028**: System MUST provide a default set of idea categories: cost reduction, revenue growth, customer experience, operational efficiency, compliance, research.
- **FR-029**: System MUST allow admins to add or rename idea categories.
- **FR-030**: System MUST support archiving ideas (soft-delete) rather than permanent deletion. The idea submitter, editors, and admins may archive an idea.

### Key Entities

- **Idea**: A proposed innovation concept. Key attributes: title, problem description, proposed approach, expected impact, category, pipeline stage (P1-P4), status (submitted, in_progress, archived), submitter, vote count, linked experiment ID, is_leadership_sponsored flag, timestamps.
- **Idea Vote**: A record of a user's upvote on an idea. Key attributes: idea reference, voter identity, timestamp. Unique constraint: one vote per user per idea.
- **Idea Stage Transition**: An audit record of an idea moving between pipeline stages. Key attributes: idea reference, from_stage, to_stage, rationale, actor, is_fast_track flag, timestamp.
- **Idea Category**: A classification tag for ideas. Key attributes: name, display order, is_active flag.
- **Idea Comment**: A discussion entry on an idea. Key attributes: idea reference, author, content, parent comment (for threading), timestamps.
- **Pipeline Stage (reference data)**: The four defined stages — P1 Ideation, P2 Hypothesis Validation, P3 MVP, P4 Productization — each with a name, description, order, and advisory entry criteria. Entry criteria are displayed as guidance for editors/admins but are not enforced by the system.

## Clarifications

### Session 2026-03-15

- Q: Can ideas be edited after submission? → A: Editable by submitter + editors/admins while in P1 stage only.
- Q: Who can archive ideas? → A: Submitter, editors, and admins can archive.
- Q: Are pipeline stage entry criteria enforced or advisory? → A: Advisory — displayed as guidance, not enforced by system.

## Assumptions

- The existing authentication and role system (OIDC with admin/editor/viewer roles) is used. No new auth mechanism is needed.
- The existing experiment management system (from features 001 and 002) is operational and provides the experiment creation capability that pipeline stage transitions depend on.
- The existing duplicate detection (text similarity) can be reused for idea duplicate warnings.
- Comments on ideas follow the same pattern as experiment comments (threaded, soft-deletable).
- All users (including viewers) can submit ideas and vote — innovation input should be as frictionless as possible.
- The four pipeline stages are fixed and cannot be added/removed by users. Only the category list is configurable.
- Vote counts are the primary community signal but do not create an automatic promotion threshold — stage advancement is always a deliberate human decision by an editor or admin.

## Out of Scope

- Anonymous idea submission — all ideas are attributed to their submitter.
- Downvoting — only upvotes are supported to maintain a positive innovation culture.
- Weighted voting (e.g., leadership votes count more) — each vote is equal.
- Automated stage advancement based on vote thresholds — stage transitions require human judgment.
- Idea budgeting or cost estimation at the ideation stage — spend tracking begins when an experiment is created at P2.
- Notification system for idea updates — notifications are handled by the existing notification infrastructure from feature 002.

## Success Criteria

### Measurable Outcomes

- **SC-001**: Users can submit a new idea in under 2 minutes.
- **SC-002**: The idea list loads and displays 100+ ideas with vote counts in under 2 seconds.
- **SC-003**: At least 80% of users can find and vote on an idea without guidance on first use.
- **SC-004**: Stage transitions from P1 to P2 successfully create linked experiment records 100% of the time.
- **SC-005**: The pipeline overview dashboard accurately reflects the count of ideas in each stage within 5 seconds of any stage change.
- **SC-006**: Leadership can fast-track an idea from creation to a target stage in under 1 minute.
- **SC-007**: Duplicate idea warnings trigger for ideas with greater than 30% text similarity to existing ideas.
- **SC-008**: The system supports at least 500 ideas and 5,000 votes without performance degradation.
