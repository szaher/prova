# Research: Portfolio Timeline Views

## R1: Activity Events Storage Strategy

**Decision**: Dedicated `activity_events` table with write-on-action and migration backfill.

**Rationale**: A single denormalized table enables simple pagination, filtering by event type and time range, and consistent performance regardless of portfolio size. Query-time UNION ALL across 6+ tables (history_entries, decisions, spend_records, artifacts, idea_stage_transitions, idea_comments) would be fragile, hard to paginate, and increasingly slow. A materialized view would add refresh latency and operational complexity.

**Alternatives considered**:
- Query-time aggregation (UNION ALL): Rejected — complex SQL, hard to paginate, performance degrades with data growth
- Materialized view: Rejected — refresh latency, additional operational burden, harder to filter

## R2: Event Writing Pattern

**Decision**: Inject an `ActivityWriter` interface into existing services (ExperimentService, IdeaService, etc.) that writes activity events as a side effect of mutations.

**Rationale**: This keeps event writing co-located with business logic without modifying the store layer. Services already handle transaction boundaries, so writing an activity event within the same service call is natural. This avoids triggers (which are invisible), database-level CDC (overengineered for this scale), and event sourcing (incompatible with existing CRUD architecture).

**Alternatives considered**:
- Database triggers: Rejected — invisible side effects, hard to test, limited context (no actor name)
- Middleware/interceptor: Rejected — insufficient context at HTTP layer to generate meaningful event descriptions
- Event sourcing: Rejected — fundamental architecture change, violates Lightweight by Default

## R3: Gantt/Pipeline Visualization Approach

**Decision**: Pure SVG/CSS rendering, no chart library dependency.

**Rationale**: The existing DashboardCharts component already uses this approach (donut chart, bar charts). The Gantt and Pipeline views are structurally similar — horizontal bars with colored segments. SVG provides precise control over positioning and avoids adding a heavy charting library dependency. Ant Design Charts (`@ant-design/charts`) was considered but rejected due to npm cache permission issues encountered during installation and the large dependency footprint.

**Alternatives considered**:
- @ant-design/charts: Rejected — installation issues, heavy dependency (~450KB+)
- recharts: Rejected — adds dependency for something achievable with SVG
- D3.js: Rejected — overkill for the visualization complexity needed

## R4: Backfill Strategy

**Decision**: SQL-based backfill in the UP migration script (008_activity_events.up.sql).

**Rationale**: All historical data exists in timestamped tables (history_entries, decisions, spend_records, artifacts, idea_stage_transitions). A series of INSERT...SELECT statements in the migration script can populate the activity_events table in one pass. This runs once during migration and ensures the timeline has data from day one.

**Alternatives considered**:
- Application-level backfill script: Rejected — adds operational complexity, migration is simpler and atomic
- Skip backfill: Rejected — empty timeline on launch provides poor user experience

## R5: Timeline API Structure

**Decision**: Three dedicated endpoints under `/api/v1/timeline/` — one per view.

**Rationale**: Each view has distinct query parameters, response shapes, and performance characteristics. Separate endpoints keep contracts clean and allow independent optimization. The activity feed returns paginated events; the lifecycle endpoint returns experiment bars with segments; the pipeline endpoint returns idea tracks with stage dwells.

**Alternatives considered**:
- Single endpoint with `?view=` parameter: Rejected — conflates three different response shapes
- GraphQL: Rejected — not used anywhere in the project, would add complexity
