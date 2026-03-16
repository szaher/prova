# Feature Specification: Portfolio Timeline Views

**Feature Branch**: `004-timeline-views`
**Created**: 2026-03-15
**Status**: Draft
**Input**: User description: "Timeline views for the AI Experiment Hub: 1) Activity timeline — a chronological feed of recent events across the portfolio. 2) Experiment lifecycle timeline — a Gantt-style view showing experiment duration with milestones. 3) Pipeline progression timeline — tracking ideas through P1-P4 stages over time."

## Overview

The AI Experiment Hub currently provides KPI cards, charts, and tabular views to understand the portfolio state at a point in time. Users lack temporal context — they cannot see what happened recently, how long experiments have been running, or how ideas progress through pipeline stages over time.

This feature adds three complementary timeline views that answer:
- **What just happened?** (Activity Feed)
- **How long are experiments taking?** (Lifecycle Gantt)
- **Where do ideas stall?** (Pipeline Progression)

Together, these views give leadership and experiment owners the temporal awareness needed for better decision-making, bottleneck identification, and portfolio health monitoring.

## Clarifications

### Session 2026-03-15

- Q: Should the activity feed be computed on-the-fly from existing tables or persisted as a dedicated event log? → A: Dedicated activity_events table — write an event row when actions occur, query from single table.
- Q: Should the system backfill activity events from existing historical data during migration, or only capture events going forward? → A: Backfill — migration script populates activity_events from existing historical records.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Activity Feed (Priority: P1)

As a Hub user (any role), I want to see a chronological feed of recent events across the portfolio so that I can quickly understand what changed without checking individual experiments or ideas.

Events include: experiment created, experiment status changed, decision recorded, idea submitted, idea stage transition, spend recorded, and artifact attached.

**Why this priority**: This is the highest-value, lowest-complexity timeline view. It answers the most common question — "what happened since I last checked?" — and benefits all user roles immediately.

**Independent Test**: Can be fully tested by navigating to the Activity page and verifying that recent actions (creating an experiment, submitting an idea, recording a decision) appear in reverse chronological order with correct details.

**Acceptance Scenarios**:

1. **Given** several experiments and ideas exist with recent activity, **When** a user navigates to the Activity Feed, **Then** they see a reverse-chronological list of events showing event type, title/subject, actor name, and timestamp.
2. **Given** a user is viewing the Activity Feed, **When** they filter by event type (e.g., "Decisions only"), **Then** only matching events are displayed.
3. **Given** a user is viewing the Activity Feed, **When** they filter by time range (e.g., "Last 7 days"), **Then** only events within that range are displayed.
4. **Given** the Activity Feed contains many events, **When** the user scrolls to the bottom of the visible events, **Then** more events load automatically or a "Load More" control is available.
5. **Given** an event references a specific experiment or idea, **When** the user clicks on the event subject, **Then** they are navigated to that experiment or idea detail page.
6. **Given** no events exist in the selected time range, **When** the user views the Activity Feed, **Then** an appropriate empty state is displayed.

---

### User Story 2 - Experiment Lifecycle Timeline (Priority: P2)

As a portfolio manager or leadership reviewer, I want to see a Gantt-style visualization showing each experiment's duration from creation to decision, with milestone markers for status changes, so that I can identify bottlenecks, long-running experiments, and compare lifecycle durations across the portfolio.

**Why this priority**: This view is critical for portfolio reviews and identifying experiments that are stalling without decisions. It requires aggregation across experiments and visual rendering, making it more complex than the activity feed.

**Independent Test**: Can be tested by viewing the Lifecycle Timeline page with several experiments in various statuses and verifying that horizontal bars represent each experiment's duration, milestone markers appear at status change points, and the visualization is sortable by duration or start date.

**Acceptance Scenarios**:

1. **Given** multiple experiments exist with different creation dates and statuses, **When** a user opens the Lifecycle Timeline, **Then** each experiment is displayed as a horizontal bar spanning from creation date to current date (or decision date if decided), with the experiment title as a label.
2. **Given** an experiment has undergone status changes (e.g., proposed → active → under_review), **When** the user views its bar in the timeline, **Then** milestone markers or color segments indicate when each status change occurred.
3. **Given** the lifecycle timeline is displayed, **When** the user sorts by "Duration (longest first)", **Then** experiments are reordered with the longest-running at the top.
4. **Given** the lifecycle timeline is displayed, **When** the user filters by status (e.g., "Active only"), **Then** only experiments matching that status are shown.
5. **Given** an experiment has a recorded decision, **When** the user views its bar, **Then** the bar ends at the decision date and shows the decision outcome (Stop, Continue, Standardize, Productize) as a distinct marker.
6. **Given** the user hovers over or clicks an experiment bar, **When** the tooltip or detail panel appears, **Then** it shows experiment title, owner, team, duration in days, current status, and a link to the experiment detail page.

---

### User Story 3 - Pipeline Progression Timeline (Priority: P3)

As a portfolio manager, I want to see how ideas move through the innovation pipeline stages (P1 → P2 → P3 → P4) over time, so that I can identify where ideas stall, measure stage velocity, and understand pipeline throughput.

**Why this priority**: This view provides strategic insight into the innovation pipeline health. It depends on having sufficient idea data with stage transitions, making it the least critical for initial launch but the most valuable for long-term pipeline optimization.

**Independent Test**: Can be tested by viewing the Pipeline Progression page with ideas that have stage transition history and verifying that each idea's journey through stages is shown over time, with visible dwell times per stage.

**Acceptance Scenarios**:

1. **Given** ideas exist with stage transition history, **When** a user opens the Pipeline Progression Timeline, **Then** each idea is displayed as a horizontal track showing colored segments for each pipeline stage it has occupied, with segment width proportional to time spent in that stage.
2. **Given** the Pipeline Progression Timeline is displayed, **When** the user views the visualization, **Then** aggregate statistics are shown: average dwell time per stage, number of ideas currently in each stage, and overall pipeline throughput (ideas reaching P4 per month).
3. **Given** an idea has been in P1 for more than 30 days without advancing, **When** the user views the timeline, **Then** that idea is visually highlighted as potentially stalled.
4. **Given** the Pipeline Progression Timeline is displayed, **When** the user filters by category, **Then** only ideas in the selected category are shown and aggregate statistics update accordingly.
5. **Given** the user clicks on an idea in the timeline, **When** the detail interaction occurs, **Then** they are navigated to the idea detail page.

---

### Edge Cases

- What happens when the portfolio has no events (fresh installation)? The Activity Feed shows an empty state with guidance text.
- What happens when an experiment has no status change history? It appears as a single-segment bar from creation to now with no milestones.
- What happens when an idea was created directly in a stage other than P1 (e.g., leadership-sponsored fast-track)? The pipeline progression shows it starting from its initial stage, not P1.
- How does the system handle events from before the timeline feature existed? A one-time migration backfills activity_events from existing historical records (history_entries, decisions, idea_stage_transitions, spend_records, artifacts). No events are lost.
- What happens when hundreds of experiments appear on the Gantt view? The view supports vertical scrolling and optional filtering/grouping by team or status to manage visual density.

## Requirements *(mandatory)*

### Functional Requirements

**Activity Feed**

- **FR-001**: System MUST persist activity events to a dedicated activity_events table as they occur (experiment creation, status changes, decisions, spend records, artifacts, idea submission, idea stage transitions, votes reaching thresholds). The activity feed MUST be served by querying this single table.
- **FR-002**: System MUST display each event with: event type icon, descriptive summary, actor name, timestamp (relative and absolute), and a link to the related entity.
- **FR-003**: System MUST support filtering the activity feed by event type (experiment events, idea events, decisions, or all).
- **FR-004**: System MUST support filtering the activity feed by time range with presets (Today, Last 7 days, Last 30 days, Last 90 days) and a custom date range option.
- **FR-005**: System MUST paginate or incrementally load activity events to handle large event volumes, displaying a minimum of 25 events per page/load.
- **FR-006**: System MUST display the activity feed in reverse chronological order by default.

**Experiment Lifecycle Timeline**

- **FR-007**: System MUST render a Gantt-style visualization where each experiment is a horizontal bar spanning from its creation date to its decision date (or current date if no decision exists).
- **FR-008**: System MUST visually differentiate experiment status segments within each bar using distinct colors (one color per status: proposed, active, under_review, decided, archived).
- **FR-009**: System MUST display milestone markers at points where an experiment changed status.
- **FR-010**: System MUST support sorting the lifecycle view by: start date, duration, status, or team.
- **FR-011**: System MUST support filtering the lifecycle view by experiment status and team.
- **FR-012**: System MUST show a tooltip or detail panel on hover/click that includes experiment title, owner, team, duration in days, current status, and decision outcome (if any).
- **FR-013**: System MUST provide a link from each experiment bar to the experiment detail page.

**Pipeline Progression Timeline**

- **FR-014**: System MUST render a visualization where each idea is a horizontal track showing colored segments for each pipeline stage, with segment width proportional to the time the idea spent (or is spending) in that stage.
- **FR-015**: System MUST use the four defined pipeline stage colors consistently: P1 (blue), P2 (orange), P3 (green), P4 (purple).
- **FR-016**: System MUST display aggregate statistics alongside the timeline: average dwell time per stage, count of ideas per stage, and pipeline throughput (ideas that reached P4 in the selected time period).
- **FR-017**: System MUST visually highlight ideas that have been in any single stage for more than 30 days as "potentially stalled."
- **FR-018**: System MUST support filtering the pipeline view by idea category.
- **FR-019**: System MUST provide a link from each idea track to the idea detail page.

**Navigation and Access**

- **FR-020**: System MUST provide a "Timeline" navigation entry accessible to all authenticated users (Viewer, Editor, Admin roles).
- **FR-021**: System MUST allow switching between the three timeline views (Activity Feed, Lifecycle, Pipeline) via tabs or a similar navigation control on the Timeline page.
- **FR-022**: The Activity Feed MUST be the default view when a user navigates to the Timeline page.

### Key Entities

- **Activity Event**: A persisted, denormalized record written to a dedicated activity_events table when portfolio actions occur. Key attributes: event type, entity type (experiment or idea), entity ID, entity title, actor name, timestamp, summary text. Events are written at action time, not computed retroactively.
- **Lifecycle Segment**: A derived view of an experiment's time in each status — computed from the experiment's history entries. Key attributes: experiment ID, status, start timestamp, end timestamp (or null if current).
- **Stage Dwell**: A derived view of an idea's time in each pipeline stage — computed from idea stage transitions. Key attributes: idea ID, stage, entered timestamp, exited timestamp (or null if current), duration in days.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can identify the 5 most recent portfolio changes within 10 seconds of opening the Activity Feed.
- **SC-002**: Users can identify the longest-running active experiment within 15 seconds using the Lifecycle Timeline.
- **SC-003**: Users can identify which pipeline stage has the highest average dwell time within 15 seconds using the Pipeline Progression view.
- **SC-004**: All three timeline views load and render within 3 seconds for portfolios containing up to 200 experiments and 500 ideas.
- **SC-005**: Users can filter any timeline view to a specific subset (by type, status, time range, or category) with a single interaction.
- **SC-006**: Every event or entity displayed in a timeline view is clickable and navigates to the correct detail page.

## Assumptions

- All required source data already exists in the system: experiment history entries contain status change timestamps, idea stage transitions record from/to stages with timestamps, decisions and spend records have created_at timestamps. A migration script will backfill the activity_events table from these existing records to ensure the timeline is populated on launch.
- The Activity Feed does not require real-time push updates; polling or refresh-on-navigation is sufficient for MVP.
- The Gantt and Pipeline views are read-only visualizations — users cannot modify experiments or ideas from within the timeline views.
- Timeline views respect existing role-based access — all authenticated users can view timelines, but the data shown is the same data available elsewhere in the Hub (no new access restrictions needed).
- The "potentially stalled" threshold of 30 days for pipeline ideas is a reasonable default; making this configurable is out of scope for MVP.

## Out of Scope

- Real-time live-updating event stream (WebSocket/SSE push)
- Exporting timeline views to PDF or image formats
- Custom timeline views or user-defined event filters saved as presets
- Timeline annotations or comments (users comment on experiments/ideas directly, not on the timeline)
- Configurable stale thresholds per stage or per team
