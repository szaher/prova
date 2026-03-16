package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
)

// ActivityEventStore defines persistence for activity events
type ActivityEventStore interface {
	ListEvents(ctx context.Context, filters domain.ActivityEventFilters) ([]domain.ActivityEvent, int, error)
}

// ActivityService handles timeline-related business logic
type ActivityService struct {
	events ActivityEventStore
	pool   *pgxpool.Pool
}

// NewActivityService creates a new activity service
func NewActivityService(events ActivityEventStore, pool *pgxpool.Pool) *ActivityService {
	return &ActivityService{
		events: events,
		pool:   pool,
	}
}

// ListActivity returns paginated activity events
func (s *ActivityService) ListActivity(ctx context.Context, filters domain.ActivityEventFilters) (*domain.ActivityEventListResponse, error) {
	events, total, err := s.events.ListEvents(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("failed to list activity events: %w", err)
	}
	if events == nil {
		events = []domain.ActivityEvent{}
	}

	page := filters.Page
	if page < 1 {
		page = 1
	}
	perPage := filters.PerPage
	if perPage < 1 {
		perPage = 25
	}
	if perPage > 100 {
		perPage = 100
	}

	return &domain.ActivityEventListResponse{
		Events:  events,
		Page:    page,
		PerPage: perPage,
		Total:   total,
	}, nil
}

// GetLifecycleData computes experiment lifecycle segments for Gantt rendering
func (s *ActivityService) GetLifecycleData(ctx context.Context, filters domain.LifecycleFilters) (*domain.LifecycleResponse, error) {
	// Query experiments with optional status/team filters
	var conditions []string
	var args []interface{}
	argIdx := 0

	if filters.Status != nil && *filters.Status != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("e.status = $%d", argIdx))
		args = append(args, *filters.Status)
	}
	if filters.Team != nil && *filters.Team != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("e.team = $%d", argIdx))
		args = append(args, *filters.Team)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	expQuery := fmt.Sprintf(`
		SELECT e.id, e.title, e.owner_name, e.team, e.status, e.created_at, e.closed_at
		FROM experiments e
		%s
	`, whereClause)

	rows, err := s.pool.Query(ctx, expQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query experiments: %w", err)
	}
	defer rows.Close()

	type expRow struct {
		ID        uuid.UUID
		Title     string
		OwnerName string
		Team      string
		Status    string
		CreatedAt time.Time
		ClosedAt  *time.Time
	}

	var experiments []expRow
	for rows.Next() {
		var exp expRow
		if err := rows.Scan(&exp.ID, &exp.Title, &exp.OwnerName, &exp.Team, &exp.Status, &exp.CreatedAt, &exp.ClosedAt); err != nil {
			return nil, fmt.Errorf("failed to scan experiment: %w", err)
		}
		experiments = append(experiments, exp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating experiments: %w", err)
	}

	// For each experiment, get status change history and latest decision
	var result []domain.LifecycleExperiment
	now := time.Now()

	for _, exp := range experiments {
		// Get status changes from history
		historyRows, err := s.pool.Query(ctx, `
			SELECT COALESCE(new_value->>'to', new_value->>'status', '') as new_status, created_at
			FROM history_entries
			WHERE experiment_id = $1 AND entry_type = 'status_change'
			ORDER BY created_at ASC
		`, exp.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to query history for experiment %s: %w", exp.ID, err)
		}

		type statusChange struct {
			Status    string
			Timestamp time.Time
		}
		var changes []statusChange
		for historyRows.Next() {
			var sc statusChange
			if err := historyRows.Scan(&sc.Status, &sc.Timestamp); err != nil {
				historyRows.Close()
				return nil, fmt.Errorf("failed to scan history entry: %w", err)
			}
			changes = append(changes, sc)
		}
		historyRows.Close()

		// Build segments
		var segments []domain.LifecycleSegment
		if len(changes) == 0 {
			// No history — single segment from creation to now
			endAt := exp.ClosedAt
			segments = append(segments, domain.LifecycleSegment{
				Status:    string(exp.Status),
				StartedAt: exp.CreatedAt,
				EndedAt:   endAt,
			})
		} else {
			// First segment: from creation to first status change
			segments = append(segments, domain.LifecycleSegment{
				Status:    changes[0].Status, // The first recorded "to" status
				StartedAt: exp.CreatedAt,
				EndedAt:   nil,
			})

			// If the first change happened after creation, insert an initial segment
			if len(changes) > 0 {
				// Reconstruct: the experiment started in some status, then changed
				// We'll use "proposed" as default initial, unless the first change says otherwise
				segments = nil
				initialStatus := "proposed"
				segments = append(segments, domain.LifecycleSegment{
					Status:    initialStatus,
					StartedAt: exp.CreatedAt,
					EndedAt:   &changes[0].Timestamp,
				})

				for i, ch := range changes {
					var endAt *time.Time
					if i+1 < len(changes) {
						endAt = &changes[i+1].Timestamp
					} else if exp.ClosedAt != nil {
						endAt = exp.ClosedAt
					}
					segments = append(segments, domain.LifecycleSegment{
						Status:    ch.Status,
						StartedAt: ch.Timestamp,
						EndedAt:   endAt,
					})
				}
			}
		}

		// Get latest decision
		var decidedAt *time.Time
		var decisionOutcome *string
		var decRow struct {
			DecisionType string
			CreatedAt    time.Time
		}
		err = s.pool.QueryRow(ctx, `
			SELECT decision_type, created_at
			FROM decisions
			WHERE experiment_id = $1
			ORDER BY created_at DESC
			LIMIT 1
		`, exp.ID).Scan(&decRow.DecisionType, &decRow.CreatedAt)
		if err == nil {
			decidedAt = &decRow.CreatedAt
			decisionOutcome = &decRow.DecisionType
		}

		endDate := now
		if exp.ClosedAt != nil {
			endDate = *exp.ClosedAt
		}
		durationDays := int(math.Ceil(endDate.Sub(exp.CreatedAt).Hours() / 24))

		result = append(result, domain.LifecycleExperiment{
			ID:              exp.ID,
			Title:           exp.Title,
			OwnerName:       exp.OwnerName,
			Team:            exp.Team,
			Status:          string(exp.Status),
			CreatedAt:       exp.CreatedAt,
			DecidedAt:       decidedAt,
			DecisionOutcome: decisionOutcome,
			DurationDays:    durationDays,
			Segments:        segments,
		})
	}

	// Sort
	sortField := filters.Sort
	if sortField == "" {
		sortField = "start_date"
	}
	order := strings.ToLower(filters.Order)
	if order == "" {
		order = "asc"
	}

	sort.Slice(result, func(i, j int) bool {
		var less bool
		switch sortField {
		case "duration":
			less = result[i].DurationDays < result[j].DurationDays
		case "status":
			less = result[i].Status < result[j].Status
		case "team":
			less = result[i].Team < result[j].Team
		default: // start_date
			less = result[i].CreatedAt.Before(result[j].CreatedAt)
		}
		if order == "desc" {
			return !less
		}
		return less
	})

	return &domain.LifecycleResponse{
		Experiments: result,
		Total:       len(result),
	}, nil
}

// GetPipelineData computes idea pipeline progression with stage dwells and aggregates
func (s *ActivityService) GetPipelineData(ctx context.Context, filters domain.PipelineFilters) (*domain.PipelineResponse, error) {
	// Query ideas with optional filters
	var conditions []string
	var args []interface{}
	argIdx := 0

	if !filters.IncludeArchived {
		conditions = append(conditions, "i.status != 'archived'")
	}
	if filters.CategoryID != nil {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("i.category_id = $%d", argIdx))
		args = append(args, *filters.CategoryID)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	ideaQuery := fmt.Sprintf(`
		SELECT i.id, i.title, COALESCE(c.name, '') as category_name,
		       i.pipeline_stage, i.is_leadership_sponsored, i.created_at
		FROM ideas i
		LEFT JOIN idea_categories c ON c.id = i.category_id
		%s
		ORDER BY i.created_at ASC
	`, whereClause)

	rows, err := s.pool.Query(ctx, ideaQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query ideas: %w", err)
	}
	defer rows.Close()

	type ideaRow struct {
		ID                    uuid.UUID
		Title                 string
		CategoryName          string
		CurrentStage          string
		IsLeadershipSponsored bool
		CreatedAt             time.Time
	}

	var ideas []ideaRow
	for rows.Next() {
		var idea ideaRow
		if err := rows.Scan(&idea.ID, &idea.Title, &idea.CategoryName,
			&idea.CurrentStage, &idea.IsLeadershipSponsored, &idea.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan idea: %w", err)
		}
		ideas = append(ideas, idea)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ideas: %w", err)
	}

	now := time.Now()
	var pipelineIdeas []domain.PipelineIdea

	// Aggregate tracking
	stageTotalDwell := map[string]float64{}
	stageCount := map[string]int{}
	currentStageCount := map[string]int{
		"p1_ideation": 0, "p2_hypothesis": 0, "p3_mvp": 0, "p4_productization": 0,
	}
	throughputP4 := 0
	ninetyDaysAgo := now.AddDate(0, 0, -90)

	for _, idea := range ideas {
		// Get stage transitions
		transRows, err := s.pool.Query(ctx, `
			SELECT from_stage, to_stage, created_at
			FROM idea_stage_transitions
			WHERE idea_id = $1
			ORDER BY created_at ASC
		`, idea.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to query transitions for idea %s: %w", idea.ID, err)
		}

		type transition struct {
			FromStage string
			ToStage   string
			Timestamp time.Time
		}
		var transitions []transition
		for transRows.Next() {
			var t transition
			if err := transRows.Scan(&t.FromStage, &t.ToStage, &t.Timestamp); err != nil {
				transRows.Close()
				return nil, fmt.Errorf("failed to scan transition: %w", err)
			}
			transitions = append(transitions, t)
		}
		transRows.Close()

		// Build stage dwells
		var stages []domain.StageDwell

		if len(transitions) == 0 {
			// No transitions — single stage from creation to now
			dwellDays := int(math.Ceil(now.Sub(idea.CreatedAt).Hours() / 24))
			isStalled := dwellDays > 30
			stages = append(stages, domain.StageDwell{
				Stage:     idea.CurrentStage,
				EnteredAt: idea.CreatedAt,
				DwellDays: dwellDays,
				IsStalled: isStalled,
			})
			stageTotalDwell[idea.CurrentStage] += float64(dwellDays)
			stageCount[idea.CurrentStage]++
		} else {
			// First stage: from creation to first transition
			firstStage := transitions[0].FromStage
			dwellDays := int(math.Ceil(transitions[0].Timestamp.Sub(idea.CreatedAt).Hours() / 24))
			exitedAt := transitions[0].Timestamp
			stages = append(stages, domain.StageDwell{
				Stage:     firstStage,
				EnteredAt: idea.CreatedAt,
				ExitedAt:  &exitedAt,
				DwellDays: dwellDays,
				IsStalled: false,
			})
			stageTotalDwell[firstStage] += float64(dwellDays)
			stageCount[firstStage]++

			// Middle stages
			for i, t := range transitions {
				enteredAt := t.Timestamp
				var exitTime *time.Time
				var dwell int
				if i+1 < len(transitions) {
					exitTime = &transitions[i+1].Timestamp
					dwell = int(math.Ceil(transitions[i+1].Timestamp.Sub(enteredAt).Hours() / 24))
				} else {
					// Current stage
					dwell = int(math.Ceil(now.Sub(enteredAt).Hours() / 24))
				}
				isStalled := exitTime == nil && dwell > 30
				stages = append(stages, domain.StageDwell{
					Stage:     t.ToStage,
					EnteredAt: enteredAt,
					ExitedAt:  exitTime,
					DwellDays: dwell,
					IsStalled: isStalled,
				})
				stageTotalDwell[t.ToStage] += float64(dwell)
				stageCount[t.ToStage]++

				// Check P4 throughput
				if t.ToStage == "p4_productization" && t.Timestamp.After(ninetyDaysAgo) {
					throughputP4++
				}
			}
		}

		currentStageCount[idea.CurrentStage]++

		pipelineIdeas = append(pipelineIdeas, domain.PipelineIdea{
			ID:                    idea.ID,
			Title:                 idea.Title,
			CategoryName:          idea.CategoryName,
			CurrentStage:          idea.CurrentStage,
			IsLeadershipSponsored: idea.IsLeadershipSponsored,
			CreatedAt:             idea.CreatedAt,
			Stages:                stages,
		})
	}

	// Compute averages
	avgDwell := map[string]float64{
		"p1_ideation": 0, "p2_hypothesis": 0, "p3_mvp": 0, "p4_productization": 0,
	}
	for stage, total := range stageTotalDwell {
		if count, ok := stageCount[stage]; ok && count > 0 {
			avgDwell[stage] = math.Round(total/float64(count)*10) / 10
		}
	}

	return &domain.PipelineResponse{
		Ideas: pipelineIdeas,
		Aggregate: domain.PipelineAggregate{
			AvgDwellDays:           avgDwell,
			CountPerStage:          currentStageCount,
			ThroughputP4Last90Days: throughputP4,
		},
		Total: len(pipelineIdeas),
	}, nil
}
