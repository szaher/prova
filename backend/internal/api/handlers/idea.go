package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// IdeaHandler handles idea API endpoints.
type IdeaHandler struct {
	ideas *service.IdeaService
}

// NewIdeaHandler creates a new idea handler.
func NewIdeaHandler(ideas *service.IdeaService) *IdeaHandler {
	return &IdeaHandler{ideas: ideas}
}

// --- Request types ---

type createIdeaRequest struct {
	Title              string    `json:"title"`
	ProblemDescription string    `json:"problem_description"`
	ProposedApproach   string    `json:"proposed_approach"`
	ExpectedImpact     string    `json:"expected_impact"`
	CategoryID         uuid.UUID `json:"category_id"`
}

type updateIdeaRequest struct {
	Title              *string    `json:"title"`
	ProblemDescription *string    `json:"problem_description"`
	ProposedApproach   *string    `json:"proposed_approach"`
	ExpectedImpact     *string    `json:"expected_impact"`
	CategoryID         *uuid.UUID `json:"category_id"`
}

type checkDuplicatesRequest struct {
	Title              string `json:"title"`
	ProblemDescription string `json:"problem_description"`
}

type advanceStageRequest struct {
	Rationale string `json:"rationale"`
}

type regressStageRequest struct {
	TargetStage domain.PipelineStage `json:"target_stage"`
	Rationale   string               `json:"rationale"`
}

type fastTrackRequest struct {
	TargetStage domain.PipelineStage `json:"target_stage"`
	Rationale   string               `json:"rationale"`
}

type createIdeaCategoryRequest struct {
	Name         string `json:"name"`
	DisplayOrder int    `json:"display_order"`
}

type updateIdeaCategoryRequest struct {
	Name         *string `json:"name"`
	DisplayOrder *int    `json:"display_order"`
}

type createIdeaCommentRequest struct {
	Content  string     `json:"content"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

// --- Idea CRUD ---

// CreateIdea handles POST /api/v1/ideas
func (h *IdeaHandler) CreateIdea(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var req createIdeaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	idea, err := h.ideas.Create(r.Context(), req.Title, req.ProblemDescription, req.ProposedApproach, req.ExpectedImpact, req.CategoryID, user.SubjectID, user.DisplayName)
	if err != nil {
		if errors.Is(err, service.ErrMissingIdeaFields) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, idea)
}

// ListIdeas handles GET /api/v1/ideas
func (h *IdeaHandler) ListIdeas(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	filters := domain.IdeaListFilters{
		Sort:    r.URL.Query().Get("sort"),
		Order:   r.URL.Query().Get("order"),
		Page:    1,
		PerPage: 20,
	}

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			filters.Page = p
		}
	}
	if ppStr := r.URL.Query().Get("per_page"); ppStr != "" {
		if pp, err := strconv.Atoi(ppStr); err == nil && pp > 0 && pp <= 100 {
			filters.PerPage = pp
		}
	}

	if catIDStr := r.URL.Query().Get("category_id"); catIDStr != "" {
		if catID, err := uuid.Parse(catIDStr); err == nil {
			filters.CategoryID = &catID
		}
	}
	if stageStr := r.URL.Query().Get("pipeline_stage"); stageStr != "" {
		stage := domain.PipelineStage(stageStr)
		if stage.IsValid() {
			filters.PipelineStage = &stage
		}
	}
	if statusStr := r.URL.Query().Get("status"); statusStr != "" {
		status := domain.IdeaStatus(statusStr)
		if status.IsValid() {
			filters.Status = &status
		}
	}

	ideas, total, err := h.ideas.List(r.Context(), filters, user.SubjectID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if ideas == nil {
		ideas = []domain.Idea{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"ideas":    ideas,
		"total":    total,
		"page":     filters.Page,
		"per_page": filters.PerPage,
	})
}

// GetIdea handles GET /api/v1/ideas/{ideaID}
func (h *IdeaHandler) GetIdea(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	idea, err := h.ideas.Get(r.Context(), ideaID, user.SubjectID)
	if err != nil {
		if errors.Is(err, service.ErrIdeaNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "idea not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, idea)
}

// UpdateIdea handles PATCH /api/v1/ideas/{ideaID}
func (h *IdeaHandler) UpdateIdea(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	var req updateIdeaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	idea, err := h.ideas.Update(r.Context(), ideaID, req.Title, req.ProblemDescription, req.ProposedApproach, req.ExpectedImpact, req.CategoryID, user.SubjectID, string(user.Role))
	if err != nil {
		if errors.Is(err, service.ErrIdeaNotInP1) || errors.Is(err, service.ErrMissingIdeaFields) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrIdeaNotAuthorized) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrIdeaNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "idea not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, idea)
}

// ArchiveIdea handles POST /api/v1/ideas/{ideaID}/archive
func (h *IdeaHandler) ArchiveIdea(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	if err := h.ideas.Archive(r.Context(), ideaID, user.SubjectID, string(user.Role)); err != nil {
		if errors.Is(err, service.ErrIdeaNotAuthorized) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrIdeaNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "idea not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "archived"})
}

// CheckDuplicates handles POST /api/v1/ideas/check-duplicates
func (h *IdeaHandler) CheckDuplicates(w http.ResponseWriter, r *http.Request) {
	var req checkDuplicatesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	similar, err := h.ideas.CheckDuplicates(r.Context(), req.Title, req.ProblemDescription)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if similar == nil {
		similar = []domain.SimilarIdea{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"similar_ideas": similar,
	})
}

// --- Voting ---

// ToggleVote handles POST /api/v1/ideas/{ideaID}/vote
func (h *IdeaHandler) ToggleVote(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	voted, count, err := h.ideas.ToggleVote(r.Context(), ideaID, user.SubjectID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"voted":      voted,
		"vote_count": count,
	})
}

// --- Stage Transitions ---

// AdvanceStage handles POST /api/v1/ideas/{ideaID}/advance
func (h *IdeaHandler) AdvanceStage(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	var req advanceStageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	idea, err := h.ideas.AdvanceStage(r.Context(), ideaID, req.Rationale, user.SubjectID, user.DisplayName, string(user.Role))
	if err != nil {
		if errors.Is(err, service.ErrRationaleRequired) || errors.Is(err, service.ErrIdeaAlreadyAtP4) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrIdeaNotAuthorized) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrIdeaNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "idea not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, idea)
}

// RegressStage handles POST /api/v1/ideas/{ideaID}/regress
func (h *IdeaHandler) RegressStage(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	var req regressStageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	idea, err := h.ideas.RegressStage(r.Context(), ideaID, req.TargetStage, req.Rationale, user.SubjectID, user.DisplayName, string(user.Role))
	if err != nil {
		if errors.Is(err, service.ErrRationaleRequired) || errors.Is(err, service.ErrInvalidTargetStage) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrIdeaNotAuthorized) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, idea)
}

// FastTrack handles POST /api/v1/ideas/{ideaID}/fast-track
func (h *IdeaHandler) FastTrack(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	var req fastTrackRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	idea, err := h.ideas.FastTrack(r.Context(), ideaID, req.TargetStage, req.Rationale, user.SubjectID, user.DisplayName)
	if err != nil {
		if errors.Is(err, service.ErrRationaleRequired) || errors.Is(err, service.ErrInvalidTargetStage) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrIdeaNotAuthorized) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, idea)
}

// --- Categories ---

// ListCategories handles GET /api/v1/ideas/categories
func (h *IdeaHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := h.ideas.ListCategories(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if categories == nil {
		categories = []domain.IdeaCategory{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"categories": categories,
	})
}

// CreateCategory handles POST /api/v1/ideas/categories
func (h *IdeaHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var req createIdeaCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	cat, err := h.ideas.CreateCategory(r.Context(), req.Name, req.DisplayOrder)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, cat)
}

// UpdateCategory handles PATCH /api/v1/ideas/categories/{categoryID}
func (h *IdeaHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	catID, err := uuid.Parse(chi.URLParam(r, "categoryID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid category ID"})
		return
	}

	var req updateIdeaCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	cat, err := h.ideas.UpdateCategory(r.Context(), catID, req.Name, req.DisplayOrder)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, cat)
}

// --- Comments ---

// ListIdeaComments handles GET /api/v1/ideas/{ideaID}/comments
func (h *IdeaHandler) ListIdeaComments(w http.ResponseWriter, r *http.Request) {
	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	page := 1
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	perPage := 20
	if ppStr := r.URL.Query().Get("per_page"); ppStr != "" {
		if pp, err := strconv.Atoi(ppStr); err == nil && pp > 0 && pp <= 100 {
			perPage = pp
		}
	}

	comments, total, err := h.ideas.ListComments(r.Context(), ideaID, page, perPage)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if comments == nil {
		comments = []domain.IdeaComment{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"comments": comments,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

// CreateIdeaComment handles POST /api/v1/ideas/{ideaID}/comments
func (h *IdeaHandler) CreateIdeaComment(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	ideaID, err := uuid.Parse(chi.URLParam(r, "ideaID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid idea ID"})
		return
	}

	var req createIdeaCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	comment, err := h.ideas.CreateComment(r.Context(), ideaID, user.SubjectID, user.DisplayName, req.Content, req.ParentID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, comment)
}

// DeleteIdeaComment handles DELETE /api/v1/ideas/{ideaID}/comments/{commentID}
func (h *IdeaHandler) DeleteIdeaComment(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	commentID, err := uuid.Parse(chi.URLParam(r, "commentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid comment ID"})
		return
	}

	if err := h.ideas.DeleteComment(r.Context(), commentID, user.SubjectID, string(user.Role)); err != nil {
		if errors.Is(err, service.ErrIdeaNotAuthorized) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// --- Pipeline Summary ---

// GetPipelineSummary handles GET /api/v1/ideas/pipeline-summary
func (h *IdeaHandler) GetPipelineSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.ideas.GetPipelineSummary(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, summary)
}
