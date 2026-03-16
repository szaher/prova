package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// SubResourceHandler handles metrics, spend, artifacts, decisions, scoring, and history endpoints.
type SubResourceHandler struct {
	metrics        service.MetricStore
	spend          service.SpendStore
	artifacts      service.ArtifactStore
	decisions      service.DecisionStore
	scoring        *service.ScoringService
	history        *service.HistoryService
	experiments    service.ExperimentStore
	activityWriter *service.ActivityWriter
}

// NewSubResourceHandler creates a new sub-resource handler.
func NewSubResourceHandler(
	metrics service.MetricStore,
	spend service.SpendStore,
	artifacts service.ArtifactStore,
	decisions service.DecisionStore,
	scoring *service.ScoringService,
	history *service.HistoryService,
) *SubResourceHandler {
	return &SubResourceHandler{
		metrics:   metrics,
		spend:     spend,
		artifacts: artifacts,
		decisions: decisions,
		scoring:   scoring,
		history:   history,
	}
}

// SetActivityWriter sets the activity writer for timeline events.
func (h *SubResourceHandler) SetActivityWriter(w *service.ActivityWriter) {
	h.activityWriter = w
}

// SetExperimentStore sets the experiment store for lookups.
func (h *SubResourceHandler) SetExperimentStore(s service.ExperimentStore) {
	h.experiments = s
}

// CreateMetric handles POST /api/v1/experiments/:id/metrics.
func (h *SubResourceHandler) CreateMetric(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var req struct {
		Name                   string   `json:"name"`
		Unit                   string   `json:"unit"`
		BaselineValue          *float64 `json:"baseline_value"`
		TargetValue            *float64 `json:"target_value"`
		CurrentValue           *float64 `json:"current_value"`
		MeasurementDescription *string  `json:"measurement_description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Name == "" || req.Unit == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "name and unit are required"})
		return
	}

	metric := &domain.Metric{
		ExperimentID:           expID,
		Name:                   req.Name,
		Unit:                   req.Unit,
		BaselineValue:          req.BaselineValue,
		TargetValue:            req.TargetValue,
		CurrentValue:           req.CurrentValue,
		MeasurementDescription: req.MeasurementDescription,
	}

	if err := h.metrics.Create(r.Context(), metric); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	_ = user
	writeJSON(w, http.StatusCreated, metric)
}

// UpdateMetric handles PATCH /api/v1/experiments/:id/metrics/:metric_id.
func (h *SubResourceHandler) UpdateMetric(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	metricID, err := uuid.Parse(chi.URLParam(r, "metricID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid metric ID"})
		return
	}

	existing, err := h.metrics.GetByID(r.Context(), metricID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "metric not found"})
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if v, ok := req["name"].(string); ok {
		existing.Name = v
	}
	if v, ok := req["unit"].(string); ok {
		existing.Unit = v
	}
	if v, ok := req["baseline_value"].(float64); ok {
		existing.BaselineValue = &v
	}
	if v, ok := req["target_value"].(float64); ok {
		existing.TargetValue = &v
	}
	if v, ok := req["current_value"].(float64); ok {
		existing.CurrentValue = &v
	}

	if err := h.metrics.Update(r.Context(), existing); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	h.history.RecordMetricUpdate(r.Context(), existing.ExperimentID, existing.Name, nil, existing.CurrentValue, user.SubjectID)
	if h.activityWriter != nil && h.experiments != nil {
		if exp, err := h.experiments.GetByID(r.Context(), existing.ExperimentID); err == nil {
			h.activityWriter.RecordMetricUpdated(r.Context(), exp.ID, exp.Title, existing.Name, user.SubjectID, user.DisplayName)
		}
	}
	writeJSON(w, http.StatusOK, existing)
}

// CreateSpend handles POST /api/v1/experiments/:id/spend.
func (h *SubResourceHandler) CreateSpend(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var req struct {
		Amount       float64 `json:"amount"`
		Currency     string  `json:"currency"`
		Description  *string `json:"description"`
		RecordedDate string  `json:"recorded_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Amount <= 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "amount must be greater than 0"})
		return
	}
	if req.Currency == "" {
		req.Currency = "USD"
	}

	record := &domain.SpendRecord{
		ExperimentID: expID,
		Amount:       req.Amount,
		Currency:     req.Currency,
		Description:  req.Description,
		RecordedBy:   user.SubjectID,
	}

	if err := h.spend.Create(r.Context(), record); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	h.history.RecordSpendAdded(r.Context(), expID, req.Amount, req.Currency, user.SubjectID)
	if h.activityWriter != nil && h.experiments != nil {
		if exp, err := h.experiments.GetByID(r.Context(), expID); err == nil {
			h.activityWriter.RecordSpendAdded(r.Context(), exp.ID, exp.Title, req.Amount, req.Currency, user.SubjectID, user.DisplayName)
		}
	}
	writeJSON(w, http.StatusCreated, record)
}

// ListSpend handles GET /api/v1/experiments/:id/spend.
func (h *SubResourceHandler) ListSpend(w http.ResponseWriter, r *http.Request) {
	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	records, err := h.spend.ListByExperiment(r.Context(), expID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	total, _ := h.spend.TotalByExperiment(r.Context(), expID)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"spend_records": records,
		"total_spend":   total,
	})
}

// CreateArtifact handles POST /api/v1/experiments/:id/artifacts.
func (h *SubResourceHandler) CreateArtifact(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var req struct {
		Title        string `json:"title"`
		ArtifactType string `json:"artifact_type"`
		URL          string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Title == "" || req.ArtifactType == "" || req.URL == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "title, artifact_type, and url are required"})
		return
	}

	artifactType := domain.ArtifactType(req.ArtifactType)
	if !artifactType.IsValid() {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid artifact_type"})
		return
	}

	artifact := &domain.Artifact{
		ExperimentID: expID,
		Title:        req.Title,
		ArtifactType: artifactType,
		URL:          req.URL,
		AddedBy:      user.SubjectID,
	}

	if err := h.artifacts.Create(r.Context(), artifact); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	h.history.RecordArtifactAdded(r.Context(), expID, req.Title, req.URL, user.SubjectID)
	if h.activityWriter != nil && h.experiments != nil {
		if exp, err := h.experiments.GetByID(r.Context(), expID); err == nil {
			h.activityWriter.RecordArtifactAdded(r.Context(), exp.ID, exp.Title, req.Title, user.SubjectID, user.DisplayName)
		}
	}
	writeJSON(w, http.StatusCreated, artifact)
}

// DeleteArtifact handles DELETE /api/v1/experiments/:id/artifacts/:artifact_id.
func (h *SubResourceHandler) DeleteArtifact(w http.ResponseWriter, r *http.Request) {
	artifactID, err := uuid.Parse(chi.URLParam(r, "artifactID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid artifact ID"})
		return
	}

	if err := h.artifacts.Delete(r.Context(), artifactID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CreateDecision handles POST /api/v1/experiments/:id/decisions.
func (h *SubResourceHandler) CreateDecision(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var req struct {
		DecisionType string `json:"decision_type"`
		Rationale    string `json:"rationale"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	decisionType := domain.DecisionType(req.DecisionType)
	if !decisionType.IsValid() {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "invalid decision_type"})
		return
	}
	if req.Rationale == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "rationale is required"})
		return
	}

	decision := &domain.Decision{
		ExperimentID: expID,
		DecisionType: decisionType,
		Rationale:    req.Rationale,
		ReviewerID:   user.SubjectID,
		ReviewerName: user.DisplayName,
	}

	if err := h.decisions.Create(r.Context(), decision); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	h.history.RecordDecision(r.Context(), expID, req.DecisionType, req.Rationale, user.SubjectID)
	if h.activityWriter != nil && h.experiments != nil {
		if exp, err := h.experiments.GetByID(r.Context(), expID); err == nil {
			h.activityWriter.RecordDecisionRecorded(r.Context(), exp.ID, exp.Title, req.DecisionType, user.SubjectID, user.DisplayName)
		}
	}
	writeJSON(w, http.StatusCreated, decision)
}

// ListDecisions handles GET /api/v1/experiments/:id/decisions.
func (h *SubResourceHandler) ListDecisions(w http.ResponseWriter, r *http.Request) {
	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	decisions, err := h.decisions.ListByExperiment(r.Context(), expID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if decisions == nil {
		decisions = []domain.Decision{}
	}

	writeJSON(w, http.StatusOK, decisions)
}

// UpsertScore handles PUT /api/v1/experiments/:id/score.
func (h *SubResourceHandler) UpsertScore(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var req struct {
		Impact             int `json:"impact"`
		Feasibility        int `json:"feasibility"`
		EvidenceStrength   int `json:"evidence_strength"`
		StrategicAlignment int `json:"strategic_alignment"`
		CostEfficiency     int `json:"cost_efficiency"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	score, err := h.scoring.UpsertScore(r.Context(), expID, req.Impact, req.Feasibility, req.EvidenceStrength, req.StrategicAlignment, req.CostEfficiency, user.SubjectID)
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, score)
}

// ListHistory handles GET /api/v1/experiments/:id/history.
func (h *SubResourceHandler) ListHistory(w http.ResponseWriter, r *http.Request) {
	expID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	var entryType *string
	if v := r.URL.Query().Get("entry_type"); v != "" {
		entryType = &v
	}

	page := 1
	perPage := 50
	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			page = p
		}
	}
	if v := r.URL.Query().Get("per_page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			perPage = p
		}
	}

	entries, total, err := h.history.ListByExperiment(r.Context(), expID, entryType, page, perPage)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if entries == nil {
		entries = []domain.HistoryEntry{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
		"total":   total,
		"page":    page,
		"per_page": perPage,
	})
}
