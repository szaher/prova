# Feature Specification: Platform V2 Uplift

**Feature Branch**: `002-platform-v2-uplift`
**Created**: 2026-03-14
**Status**: Draft
**Input**: User description: "Platform V2 uplift covering critical bug fixes (user store, role management), UI modernization, experiment events and comments, Slack and email notifications for leadership, experiment MVP definitions, and business intelligence features (market analysis, GTM strategy, ROI frameworks)."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Manage users and roles reliably (Priority: P1)

An administrator can view all users who have accessed the hub, assign or change their roles, and trust that user management operations work without errors. The system persists user records so that ownership assignment, role changes, and audit trails reference real, durable user identities.

**Why this priority**: The current system has no persistent user store, meaning the admin user list only shows the current user, role updates crash the application, and owner reassignment cannot reference other users. This is a blocking defect that undermines accountability and admin workflows.

**Independent Test**: An admin opens the user management panel, sees a list of all users who have logged in, changes one user's role from viewer to editor, and confirms the change persists after refresh. A second admin assigns experiment ownership to a user selected from the user list.

**Acceptance Scenarios**:

1. **Given** multiple users have logged into the hub, **When** an admin opens user management, **Then** they see a list of all known users with their current roles and last login times.
2. **Given** an admin wants to change a user's role, **When** they select a new role and confirm, **Then** the role change is saved, takes effect immediately, and appears in the audit log.
3. **Given** an admin wants to reassign experiment ownership, **When** they open the owner picker, **Then** they can search and select from all known users, not just the current session user.
4. **Given** a user logs in for the first time via the identity provider, **When** their session is established, **Then** the system creates or updates a persistent user record with their identity, display name, and default role.

---

### User Story 2 - Experience a modern, rich interface (Priority: P1)

All users experience a polished, professional interface with consistent design language, responsive layouts, clear visual hierarchy, and intuitive interactions. The interface should feel like a purpose-built product rather than a prototype.

**Why this priority**: The current UI is functional but uses inline styles and minimal visual design. A polished interface builds trust with leadership reviewers and encourages adoption across teams. Poor UI is a top adoption risk identified in the constitution.

**Independent Test**: A user navigates through all primary screens (portfolio, experiment detail, new experiment, review summary) and finds consistent styling, responsive behavior on different screen sizes, clear navigation, loading states, and accessible interactions.

**Acceptance Scenarios**:

1. **Given** a user visits the portfolio dashboard, **When** the page loads, **Then** they see a visually polished layout with a consistent design system including typography, color palette, spacing, and card-based components.
2. **Given** a user is on any page, **When** they resize the browser window, **Then** the layout adapts responsively without horizontal scrolling or overlapping elements.
3. **Given** a user interacts with forms, tables, or controls, **When** they hover, focus, click, or submit, **Then** they see appropriate visual feedback including hover effects, focus rings, loading spinners, success confirmations, and error highlights.
4. **Given** a user navigates between pages, **When** data is loading, **Then** they see skeleton placeholders or loading indicators rather than blank screens or layout shifts.
5. **Given** a user views the experiment detail page, **When** they scan the page, **Then** information is organized into clearly labeled, collapsible sections with visual separation between metadata, metrics, evidence, decisions, and activity.

---

### User Story 3 - Track experiment activity and collaborate with comments (Priority: P2)

An experiment owner or team member can see a chronological activity feed of all events on an experiment (status changes, metric updates, spend additions, decisions, ownership changes) and add free-text comments to communicate context, questions, or observations. Other team members can read and reply to comments.

**Why this priority**: The existing history log captures system events but lacks human commentary. Experiment collaboration today requires switching to external tools (Slack, email) which fragments context and breaks the evidence trail.

**Independent Test**: A user opens an experiment, sees a unified activity timeline showing both system events and user comments in chronological order, adds a comment, and verifies it appears in the timeline with their name and timestamp. Another user views the same experiment and sees the comment.

**Acceptance Scenarios**:

1. **Given** an experiment has had multiple updates, **When** a user views the activity feed, **Then** they see all events (status changes, metric updates, spend additions, artifact links, decisions, ownership changes, and comments) in reverse chronological order with timestamps and actor names.
2. **Given** a user wants to add context to an experiment, **When** they type a comment and submit it, **Then** the comment appears immediately in the activity feed with their name, timestamp, and the full text.
3. **Given** a comment has been posted, **When** another user views the experiment, **Then** they see the comment in the activity feed and can reply to it.
4. **Given** an experiment has many activity entries, **When** a user views the feed, **Then** they can filter by event type (comments only, system events only, or all) and paginate through older entries.
5. **Given** a user adds a comment, **When** the comment is saved, **Then** it is recorded in the experiment history for audit purposes and cannot be silently deleted.

---

### User Story 4 - Receive proactive notifications via Slack and email (Priority: P2)

Leadership reviewers, experiment owners, and team members receive timely notifications about experiment lifecycle events through their preferred channels (Slack and email). This ensures stakeholders stay informed without needing to check the hub manually.

**Why this priority**: Leadership requested portfolio visibility, but the current system is pull-only. Proactive notifications close the feedback loop, reduce stale experiments, and ensure decisions and status changes reach stakeholders promptly.

**Independent Test**: An experiment owner configures Slack and email notifications for their experiment. When a decision is recorded or a status changes, a formatted notification appears in the configured Slack channel and the owner's email inbox within five minutes.

**Acceptance Scenarios**:

1. **Given** an admin configures a Slack workspace integration, **When** the integration is saved, **Then** the system can send formatted messages to specified Slack channels.
2. **Given** a user has email notifications enabled, **When** a significant event occurs on an experiment they own or follow, **Then** they receive an email summary within five minutes containing the event details and a link to the experiment.
3. **Given** an experiment status changes or a decision is recorded, **When** the event is processed, **Then** a notification is sent to the configured Slack channel with experiment title, event type, actor, and a link to the experiment detail page.
4. **Given** a user wants to control notification volume, **When** they open notification preferences, **Then** they can choose which event types trigger notifications (status changes, decisions, comments, metric updates, stale warnings) per channel.
5. **Given** an experiment has been stale for longer than the review period, **When** the system detects staleness, **Then** it sends a reminder notification to the experiment owner and portfolio managers via configured channels.
6. **Given** a leadership reviewer wants a weekly digest, **When** the digest schedule runs, **Then** they receive a summary of all experiment activity, new decisions, and flagged issues for the past week.

---

### User Story 5 - Define an MVP scope for each experiment (Priority: P3)

An experiment owner can define the minimum viable product (MVP) for their experiment by specifying core features, must-have capabilities, success thresholds, and out-of-scope items. This helps the team focus on what matters most and gives reviewers a clear picture of what "done" looks like for each experiment.

**Why this priority**: Experiments often fail because scope creeps or success is undefined. An explicit MVP definition within each experiment record forces clarity and enables reviewers to assess whether the experiment has reached its intended milestone.

**Independent Test**: A user creates a new experiment, navigates to the MVP definition section, adds core features with acceptance criteria and priority levels, marks items as in-scope or out-of-scope, and saves. A reviewer can see the MVP definition alongside the experiment hypothesis and metrics.

**Acceptance Scenarios**:

1. **Given** an experiment exists, **When** the owner opens the MVP definition section, **Then** they can add, edit, and remove feature items with fields for name, description, priority (must-have, should-have, nice-to-have), and acceptance criteria.
2. **Given** an MVP definition has multiple feature items, **When** the owner marks items as completed, **Then** the experiment shows an MVP completion percentage and a visual progress indicator.
3. **Given** a reviewer views an experiment, **When** they look at the MVP section, **Then** they can see at a glance which core features are defined, which are complete, and whether the experiment is ready for a go/no-go decision.
4. **Given** an experiment has an MVP definition, **When** the portfolio view lists experiments, **Then** the MVP completion status is visible as a summary indicator alongside other experiment metadata.
5. **Given** an owner wants to clarify scope, **When** they add out-of-scope items, **Then** those items are clearly listed separately to prevent scope creep and misaligned expectations.

---

### User Story 6 - Analyze business viability with strategic frameworks (Priority: P3)

An experiment owner or business analyst can enrich an experiment record with structured business intelligence: market analysis, go-to-market (GTM) strategy, ROI projections, competitive landscape, and risk assessment. These analyses use recognized business frameworks to ensure consistency and comparability across the portfolio.

**Why this priority**: The hub currently captures technical experiment data but lacks business context. Adding structured business analysis transforms experiments from technical proofs-of-concept into investment cases that leadership can evaluate using familiar business lenses.

**Independent Test**: A user opens an experiment, navigates to the business analysis section, fills in a market analysis using a TAM/SAM/SOM framework, adds a GTM strategy canvas, enters ROI projections with cost-benefit timeline, and saves. A reviewer can compare business viability across experiments using these standardized fields.

**Acceptance Scenarios**:

1. **Given** an experiment exists, **When** the owner opens the market analysis section, **Then** they can enter structured market sizing data using the TAM (Total Addressable Market), SAM (Serviceable Addressable Market), and SOM (Serviceable Obtainable Market) framework with currency values, sources, and confidence levels.
2. **Given** an experiment needs a go-to-market plan, **When** the owner opens the GTM section, **Then** they can fill in a structured GTM canvas covering target audience, value proposition, channels, pricing model, key partnerships, and launch timeline.
3. **Given** an experiment needs financial justification, **When** the owner opens the ROI section, **Then** they can enter projected costs (development, infrastructure, operations), projected benefits (revenue, cost savings, efficiency gains), payback period, and net present value with configurable discount rates.
4. **Given** an experiment has competitive context, **When** the owner opens the competitive analysis section, **Then** they can add competitors with feature comparison matrices and identify the experiment's unique differentiators.
5. **Given** the portfolio contains experiments with business analysis data, **When** a reviewer opens the portfolio view, **Then** they can sort and filter experiments by estimated ROI, market size, or GTM readiness to prioritize investment decisions.
6. **Given** an experiment has a risk assessment, **When** the owner fills in the risk section, **Then** they can document technical, market, regulatory, and operational risks with likelihood, impact, and mitigation strategies using a standard risk matrix.

---

### Edge Cases

- What happens when a user is deleted from the identity provider but has experiments assigned to them?
- What happens when a Slack channel is archived or deleted after being configured for notifications?
- What happens when an email address bounces repeatedly?
- How does the system handle concurrent comment submissions on the same experiment?
- What happens when a user tries to define an MVP after the experiment is already closed?
- How does the system handle currency conversion when comparing ROI across experiments in different currencies?
- What happens when a notification service (Slack or email) is temporarily unavailable?
- Comments are limited to 5,000 characters; the system rejects submissions exceeding this limit with a clear error. Business analysis text fields have a separate 20,000-character limit.
- What happens when a user removes an MVP feature item that was already marked as complete?
- How does the system handle experiments with partial business analysis data in portfolio comparisons?

## Requirements *(mandatory)*

### Functional Requirements

**User Management & Roles**

- **FR-001**: The system MUST persist user records when users first authenticate, storing their identity, display name, email, and assigning the viewer role by default.
- **FR-002**: The system MUST allow administrators to view all registered users with their current roles and last login timestamps.
- **FR-003**: The system MUST allow administrators to change any user's role (admin, editor, viewer) with the change taking effect immediately and being recorded in the audit log.
- **FR-004**: The system MUST allow administrators to search users by name or email when assigning experiment ownership.
- **FR-005**: The system MUST handle the case where a user exists in the hub but has been deactivated in the identity provider by marking them as inactive rather than deleting their records.

**UI Modernization**

- **FR-006**: The system MUST present all pages using an existing component library with a customized theme providing consistent typography, color palette, spacing scale, and component styles.
- **FR-007**: The system MUST provide responsive layouts that work correctly on screen widths from 768px to 2560px without horizontal scrolling.
- **FR-008**: The system MUST display loading states (skeleton screens or spinners) for all data-fetching operations lasting more than 200 milliseconds.
- **FR-009**: The system MUST provide visual feedback for all interactive elements including hover states, focus indicators, active states, and transition animations.
- **FR-010**: The system MUST organize experiment detail information into collapsible, clearly labeled sections with visual separation.
- **FR-011**: The system MUST display success and error notifications as dismissible toast messages rather than inline text or browser alerts.

**Experiment Activity & Comments**

- **FR-012**: The system MUST display a unified activity feed on each experiment showing all system events and user comments in reverse chronological order.
- **FR-013**: The system MUST allow authenticated users with at least viewer role to add free-text comments (up to 5,000 characters) to any experiment.
- **FR-014**: The system MUST allow users to reply to existing comments, creating a threaded conversation.
- **FR-015**: The system MUST record all comments in the experiment history for audit purposes.
- **FR-016**: The system MUST allow users to filter the activity feed by event type (all, comments only, system events only).
- **FR-017**: The system MUST paginate the activity feed, loading older entries on demand.
- **FR-018**: Comments MUST NOT be silently deletable; if deletion is supported, it MUST be recorded in the audit log.

**Notifications (Slack & Email)**

- **FR-019**: The system MUST support outbound Slack notifications by integrating with the Slack messaging platform via a workspace-level configuration. Notifications MUST be delivered asynchronously via a background worker so that user actions are not blocked by notification delivery.
- **FR-020**: The system MUST support outbound email notifications to registered users.
- **FR-021**: The system MUST send notifications for configurable event types: status changes, decisions recorded, new comments, metric updates, ownership changes, and stale experiment warnings.
- **FR-022**: The system MUST allow users to configure their notification preferences per channel (Slack, email) and per event type.
- **FR-023**: The system MUST format notifications to include experiment title, event type, actor name, summary of the change, and a direct link to the experiment.
- **FR-024**: The system MUST support a weekly digest email summarizing all experiment activity, new decisions, and flagged issues.
- **FR-025**: The system MUST retry failed notification deliveries with exponential backoff and log delivery failures.
- **FR-026**: The system MUST send stale experiment reminders to owners and portfolio managers when experiments exceed the configured review period without updates.

**MVP Definition**

- **FR-027**: The system MUST allow experiment owners to define an MVP scope containing a list of feature items.
- **FR-028**: Each MVP feature item MUST include a name, description, priority level (must-have, should-have, nice-to-have), and acceptance criteria.
- **FR-029**: The system MUST allow owners to mark MVP feature items as complete or incomplete.
- **FR-030**: The system MUST calculate and display an MVP completion percentage based on completed must-have and should-have items.
- **FR-031**: The system MUST allow owners to specify out-of-scope items to document scope boundaries.
- **FR-032**: The system MUST display MVP completion status in the portfolio view as a summary indicator.

**Business Intelligence & Strategic Frameworks**

- **FR-033**: The system MUST provide a structured market analysis section using the TAM/SAM/SOM framework, allowing entry of market size values with currency, data sources, and confidence levels (high, medium, low).
- **FR-034**: The system MUST provide a structured GTM (Go-to-Market) strategy canvas with fields for target audience, value proposition, channels, pricing model, key partnerships, and launch timeline.
- **FR-035**: The system MUST provide an ROI projection section with fields for projected costs (categorized as development, infrastructure, operations, other), projected benefits (categorized as revenue, cost savings, efficiency gains, other), payback period, and net present value.
- **FR-036**: The system MUST provide a competitive analysis section where users can add competitors and create feature comparison matrices.
- **FR-037**: The system MUST provide a risk assessment section using a standard likelihood-impact matrix, supporting technical, market, regulatory, and operational risk categories with mitigation strategies.
- **FR-038**: The system MUST allow portfolio-level sorting and filtering by estimated ROI, market size (TAM), and GTM readiness.
- **FR-039**: The system MUST support a single base currency for portfolio-level financial comparisons, configurable by administrators.

**Developer Experience & Quality**

- **FR-040**: The system MUST include comprehensive setup documentation covering local development, architecture overview, environment configuration, and contribution workflow.
- **FR-041**: The system MUST include automated tests for core business logic including experiment status state machine, scoring calculations, duplicate detection, and user role management.

### Assumptions

- The system already has a working MVP (feature 001) with experiment CRUD, portfolio view, scoring, decisions, webhooks, and history.
- The identity provider (OIDC) supplies a unique subject ID, display name, and email for each authenticated user.
- Slack integration uses a workspace-level bot token configured by an administrator.
- Email delivery uses a configurable SMTP relay or transactional email service.
- All financial values (market sizing, ROI, spend) use a single configured base currency to avoid conversion complexity in the MVP.
- Business analysis sections are optional enrichments; experiments remain valid and reviewable without them.
- The UI modernization applies to the existing page set without adding new pages beyond what new features require.
- The threaded comment model supports one level of replies (flat threading), not deeply nested threads.
- All notifications (Slack and email) are delivered asynchronously; user actions succeed regardless of notification delivery status.
- Weekly digest emails are sent at a fixed schedule configurable by administrators.
- The README and test suite are considered foundational deliverables, not optional polish.

### Key Entities

- **User**: A persistent record of an authenticated individual, including identity provider subject ID, display name, email, role, active/inactive status, and last login timestamp. Users are referenced as experiment owners, comment authors, and notification recipients.
- **Comment**: A free-text entry attached to an experiment, authored by a user, with optional parent comment reference for threading. Includes content, author reference, creation timestamp, and edit history.
- **Notification Preference**: A per-user configuration specifying which event types trigger notifications and through which channels (Slack, email, digest).
- **Notification Channel Configuration**: A system-level configuration for outbound messaging (Slack workspace token, email relay settings) managed by administrators.
- **MVP Feature Item**: A scoped deliverable within an experiment's MVP definition, including name, description, priority level, acceptance criteria, completion status, and in-scope/out-of-scope designation.
- **Market Analysis**: Structured market sizing data (TAM, SAM, SOM) with currency values, data sources, confidence levels, and date of assessment.
- **GTM Strategy**: A structured go-to-market plan with target audience, value proposition, channels, pricing model, partnerships, and timeline fields.
- **ROI Projection**: Financial projection data including categorized costs, categorized benefits, payback period, discount rate, and computed net present value.
- **Competitive Entry**: A competitor record with name, description, and feature comparison scores across user-defined dimensions.
- **Risk Entry**: A risk record with category (technical, market, regulatory, operational), description, likelihood level, impact level, computed risk score, and mitigation strategy.

## Clarifications

### Session 2026-03-14

- Q: Should the UI modernization use a custom design system or an existing component library? → A: Adopt an existing component library and customize the theme to match product branding.
- Q: What is the maximum length for user comments? → A: 5,000 characters per comment. Business analysis text fields may have separate, larger limits.
- Q: What is the default role for newly registered users? → A: Viewer (read-only). Admins must promote users to editor or admin.
- Q: Should notifications be delivered synchronously or asynchronously? → A: Asynchronously via a background worker. User actions succeed independently of notification delivery.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Administrators can view and manage all registered users and their roles without encountering errors or missing data.
- **SC-002**: All primary user flows (portfolio view, experiment creation, experiment detail, review summary) render with consistent visual design and respond to screen resizing within 1 second.
- **SC-003**: 100% of experiment lifecycle events (status changes, metric updates, decisions, ownership changes, comments) appear in the experiment activity feed within 5 seconds of occurrence.
- **SC-004**: Experiment owners and leadership reviewers receive notifications for configured events within 5 minutes via at least one channel (Slack or email).
- **SC-005**: At least 80% of active experiments have an MVP definition with at least one must-have feature item within 30 days of the feature launch.
- **SC-006**: Portfolio reviewers can compare experiments by estimated ROI or market size using standardized business analysis fields, completing the comparison in under 3 minutes.
- **SC-007**: New developers can set up a working local development environment by following the README in under 15 minutes.
- **SC-008**: Core business logic (status state machine, scoring, duplicate detection, role management) has automated test coverage that catches regressions before deployment.
- **SC-009**: Users can add a comment to an experiment and see it appear in the activity feed in under 2 seconds.
- **SC-010**: Weekly digest emails accurately summarize all experiment activity from the past 7 days without manual consolidation.
