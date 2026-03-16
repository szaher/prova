package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// TimelineHandler handles timeline API endpoints
type TimelineHandler struct {
	activity *service.ActivityService
}

// NewTimelineHandler creates a new timeline handler
func NewTimelineHandler(activity *service.ActivityService) *TimelineHandler {
	return &TimelineHandler{activity: activity}
}

// ListActivity handles GET /api/v1/timeline/activity
func (h *TimelineHandler) ListActivity(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filters := domain.ActivityEventFilters{
		Page:    1,
		PerPage: 25,
	}

	if v := q.Get("event_type"); v != "" {
		filters.EventType = &v
	}
	if v := q.Get("entity_type"); v != "" {
		filters.EntityType = &v
	}
	if v := q.Get("from"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			filters.From = &t
		}
	}
	if v := q.Get("to"); v != "" {
		if t, err := time.Parse("2006-01-02", v); err == nil {
			endOfDay := t.Add(24*time.Hour - time.Nanosecond)
			filters.To = &endOfDay
		}
	}
	if v := q.Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			filters.Page = p
		}
	}
	if v := q.Get("per_page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			filters.PerPage = p
		}
	}

	resp, err := h.activity.ListActivity(r.Context(), filters)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetLifecycle handles GET /api/v1/timeline/lifecycle
func (h *TimelineHandler) GetLifecycle(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filters := domain.LifecycleFilters{
		Sort:  q.Get("sort"),
		Order: q.Get("order"),
	}

	if v := q.Get("status"); v != "" {
		filters.Status = &v
	}
	if v := q.Get("team"); v != "" {
		filters.Team = &v
	}

	resp, err := h.activity.GetLifecycleData(r.Context(), filters)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetPipeline handles GET /api/v1/timeline/pipeline
func (h *TimelineHandler) GetPipeline(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filters := domain.PipelineFilters{}

	if v := q.Get("category_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			filters.CategoryID = &id
		}
	}
	if v := q.Get("include_archived"); v == "true" {
		filters.IncludeArchived = true
	}

	resp, err := h.activity.GetPipelineData(r.Context(), filters)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
