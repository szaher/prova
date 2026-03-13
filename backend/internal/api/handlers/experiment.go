package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/api/dto"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// ExperimentHandler handles experiment API endpoints.
type ExperimentHandler struct {
	experiments *service.ExperimentService
	duplicates  *service.DuplicateService
	hypotheses  service.HypothesisStore
	metrics     service.MetricStore
	spend       service.SpendStore
	artifacts   service.ArtifactStore
	decisions   service.DecisionStore
	scoring     *service.ScoringService
	history     *service.HistoryService
}

// NewExperimentHandler creates a new experiment handler.
func NewExperimentHandler(
	experiments *service.ExperimentService,
	duplicates *service.DuplicateService,
	hypotheses service.HypothesisStore,
	metrics service.MetricStore,
	spend service.SpendStore,
	artifacts service.ArtifactStore,
	decisions service.DecisionStore,
	scoring *service.ScoringService,
	history *service.HistoryService,
) *ExperimentHandler {
	return &ExperimentHandler{
		experiments: experiments,
		duplicates:  duplicates,
		hypotheses:  hypotheses,
		metrics:     metrics,
		spend:       spend,
		artifacts:   artifacts,
		decisions:   decisions,
		scoring:     scoring,
		history:     history,
	}
}

// Create handles POST /api/v1/experiments.
func (h *ExperimentHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var req dto.CreateExperimentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if errs := req.Validate(); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{"errors": errs})
		return
	}

	exp, hypothesis, metrics := req.ToDomain(user.SubjectID, user.DisplayName)

	if err := h.experiments.CreateExperiment(r.Context(), exp, hypothesis, metrics); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	resp := dto.FromExperiment(exp, hypothesis)
	writeJSON(w, http.StatusCreated, resp)
}

// Get handles GET /api/v1/experiments/:id — returns full detail with sub-resources.
func (h *ExperimentHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	ctx := r.Context()

	exp, err := h.experiments.GetExperiment(ctx, id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "experiment not found"})
		return
	}

	// Fetch sub-resources (ignore errors — return empty arrays/nil if unavailable)
	hypothesis, _ := h.hypotheses.GetByExperimentID(ctx, id)
	metrics, _ := h.metrics.ListByExperiment(ctx, id)
	spendRecords, _ := h.spend.ListByExperiment(ctx, id)
	artifacts, _ := h.artifacts.ListByExperiment(ctx, id)
	decisions, _ := h.decisions.ListByExperiment(ctx, id)
	score, _ := h.scoring.GetScore(ctx, id)
	historyEntries, _, _ := h.history.ListByExperiment(ctx, id, nil, 1, 100)

	if metrics == nil {
		metrics = []domain.Metric{}
	}
	if spendRecords == nil {
		spendRecords = []domain.SpendRecord{}
	}
	if artifacts == nil {
		artifacts = []domain.Artifact{}
	}
	if decisions == nil {
		decisions = []domain.Decision{}
	}
	if historyEntries == nil {
		historyEntries = []domain.HistoryEntry{}
	}

	resp := dto.ExperimentDetailResponse{
		ExperimentResponse: dto.FromExperiment(exp, hypothesis),
		Metrics:            metrics,
		SpendRecords:       spendRecords,
		Artifacts:          artifacts,
		Decisions:          decisions,
		Score:              score,
		History:            historyEntries,
	}

	writeJSON(w, http.StatusOK, resp)
}

// Update handles PATCH /api/v1/experiments/:id.
func (h *ExperimentHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var req dto.UpdateExperimentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	// Handle status transitions
	if req.Status != nil {
		newStatus := domain.ExperimentStatus(*req.Status)
		if !newStatus.IsValid() {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid status"})
			return
		}
		rationale := ""
		if req.ReopenRationale != nil {
			rationale = *req.ReopenRationale
		}
		if err := h.experiments.UpdateStatus(r.Context(), id, newStatus, rationale, user.SubjectID); err != nil {
			status := http.StatusConflict
			if err == service.ErrMissingRationale {
				status = http.StatusUnprocessableEntity
			}
			writeJSON(w, status, map[string]string{"error": err.Error()})
			return
		}
	}

	// Handle review state changes
	if req.ReviewState != nil {
		newState := domain.ReviewState(*req.ReviewState)
		if !newState.IsValid() {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid review state"})
			return
		}
		if err := h.experiments.UpdateReviewState(r.Context(), id, newState); err != nil {
			writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
			return
		}
	}

	// Handle owner reassignment (Admin only)
	if req.OwnerID != nil {
		if user.Role != domain.UserRoleAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "only admins can reassign ownership"})
			return
		}
		if err := h.experiments.UpdateOwner(r.Context(), id, *req.OwnerID, "", user.SubjectID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	// Handle field updates
	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.ProblemStatement != nil {
		updates["problem_statement"] = *req.ProblemStatement
	}
	if req.Team != nil {
		updates["team"] = *req.Team
	}
	if len(updates) > 0 {
		if _, err := h.experiments.UpdateFields(r.Context(), id, updates); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	// Fetch and return updated experiment
	exp, err := h.experiments.GetExperiment(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "experiment not found"})
		return
	}
	writeJSON(w, http.StatusOK, dto.FromExperiment(exp, nil))
}

// List handles GET /api/v1/experiments.
func (h *ExperimentHandler) List(w http.ResponseWriter, r *http.Request) {
	filters := domain.ExperimentFilters{
		Sort:  r.URL.Query().Get("sort"),
		Order: r.URL.Query().Get("order"),
	}

	if v := r.URL.Query().Get("team"); v != "" {
		filters.Team = &v
	}
	if v := r.URL.Query().Get("owner_id"); v != "" {
		filters.OwnerID = &v
	}
	if v := r.URL.Query().Get("status"); v != "" {
		filters.Status = &v
	}
	if v := r.URL.Query().Get("review_state"); v != "" {
		filters.ReviewState = &v
	}
	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			filters.Page = p
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			filters.PerPage = p
		}
	}

	experiments, total, err := h.experiments.ListExperiments(r.Context(), filters)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	items := make([]dto.ExperimentListItem, len(experiments))
	for i, exp := range experiments {
		items[i] = dto.ExperimentListItem{
			ID:          exp.ID,
			Title:       exp.Title,
			OwnerName:   exp.OwnerName,
			Team:        exp.Team,
			Status:      string(exp.Status),
			ReviewState: string(exp.ReviewState),
			UpdatedAt:   exp.UpdatedAt,
		}
	}

	writeJSON(w, http.StatusOK, dto.ExperimentListResponse{
		Experiments: items,
		Total:       total,
		Page:        filters.Page,
		PerPage:     filters.PerPage,
	})
}

// CheckDuplicates handles GET /api/v1/experiments/:id/duplicates.
func (h *ExperimentHandler) CheckDuplicates(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var threshold *float64
	if v := r.URL.Query().Get("threshold"); v != "" {
		if t, err := strconv.ParseFloat(v, 64); err == nil {
			threshold = &t
		}
	}

	similar, err := h.duplicates.CheckDuplicatesByID(r.Context(), h.experiments, id, threshold)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	items := make([]dto.SimilarExperimentItem, len(similar))
	for i, s := range similar {
		items[i] = dto.SimilarExperimentItem{
			ID:              s.ID,
			Title:           s.Title,
			SimilarityScore: s.SimilarityScore,
		}
	}

	writeJSON(w, http.StatusOK, dto.DuplicateCheckResponse{SimilarExperiments: items})
}

// writeJSON writes a JSON response.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
