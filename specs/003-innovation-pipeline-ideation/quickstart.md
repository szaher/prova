# Quickstart: Innovation Pipeline & Ideation System

**Feature**: 003-innovation-pipeline-ideation
**Date**: 2026-03-15

## Integration Scenarios

### Scenario 1: Submit and Browse Ideas (US1)

```text
1. User navigates to /ideas
2. Clicks "Submit Idea"
3. Fills form: title, problem description, approach, impact, category
4. System checks for duplicates (POST /ideas/check-duplicates)
5. If duplicates found: warning displayed, user can proceed or cancel
6. User submits (POST /ideas)
7. Idea appears in list with status "submitted", stage P1, 0 votes
8. Other users browse/filter/sort the idea list (GET /ideas)
9. User clicks an idea to see full detail (GET /ideas/{id})
```

### Scenario 2: Vote on Ideas (US2)

```text
1. User views idea list (GET /ideas)
2. Clicks upvote button on an idea (POST /ideas/{id}/vote)
3. Vote count increments, button shows "voted" state
4. User clicks upvote again (POST /ideas/{id}/vote — toggle)
5. Vote removed, count decrements
6. User sorts list by "Most Voted" (GET /ideas?sort=vote_count&order=desc)
```

### Scenario 3: Pipeline Stage Advancement (US3)

```text
1. Editor views idea in P1 with strong vote support
2. Clicks "Advance to P2" (POST /ideas/{id}/advance)
3. Enters rationale: "Strong community support, 15 votes, clear problem"
4. System creates experiment record (auto, via ExperimentService)
5. Idea updates: stage=P2, experiment_id set, transition recorded
6. User views pipeline overview on dashboard (GET /ideas/pipeline-summary)
7. Clicks P2 count to see ideas in that stage (GET /ideas?pipeline_stage=p2_hypothesis)
```

### Scenario 4: Pipeline Regression

```text
1. Editor views idea in P2 that needs more research
2. Clicks "Return to P1" (POST /ideas/{id}/regress)
3. Enters rationale: "Hypothesis needs refinement, insufficient baseline data"
4. Idea reverts to P1, transition recorded
5. Linked experiment remains (not deleted)
```

### Scenario 5: Leadership Fast-Track (US4)

```text
1. Admin creates a new idea (POST /ideas)
2. Immediately fast-tracks to P2 (POST /ideas/{id}/fast-track)
3. Enters target_stage: p2_hypothesis, rationale: "Strategic priority from CTO"
4. Idea jumps to P2 with is_leadership_sponsored=true
5. Experiment record created automatically
6. Idea shows "Leadership Sponsored" badge in list and detail
```

### Scenario 6: Comments and Discussion (US5)

```text
1. User views idea detail page
2. Writes a comment (POST /ideas/{id}/comments)
3. Another user replies to the comment (POST /ideas/{id}/comments with parent_id)
4. Comments display threaded (GET /ideas/{id}/comments)
```

### Scenario 7: Edit Idea in P1

```text
1. Submitter views their idea (still in P1)
2. Clicks "Edit" (PATCH /ideas/{id})
3. Updates problem description with more detail
4. Saves — idea updated
5. Same idea advances to P2 later
6. "Edit" button is now disabled (idea is beyond P1)
```

### Scenario 8: Archive Idea

```text
1. Submitter decides their idea is no longer relevant
2. Clicks "Archive" (POST /ideas/{id}/archive)
3. Idea status changes to "archived", hidden from default list
4. Another user filters by status=archived to see archived ideas
```

## Test Data Requirements

- 3+ users with different roles (admin, editor, viewer)
- 6 default categories seeded
- 10+ ideas across categories and pipeline stages
- Votes distributed across ideas (some with 0, some with 10+)
- At least 1 idea with experiment link (P2+)
- At least 1 leadership-sponsored idea
- Comments with threaded replies on at least 2 ideas
- At least 1 archived idea
