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

// CommentHandler handles comment API endpoints
type CommentHandler struct {
	comments *service.CommentService
}

// NewCommentHandler creates a new comment handler
func NewCommentHandler(comments *service.CommentService) *CommentHandler {
	return &CommentHandler{
		comments: comments,
	}
}

// CreateCommentRequest represents the request body for creating a comment
type CreateCommentRequest struct {
	Content  string     `json:"content"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

// CreateComment handles POST /api/v1/experiments/:experimentID/comments
func (h *CommentHandler) CreateComment(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Get experiment ID from URL
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	// Parse request body
	var req CreateCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	// Validate content length
	if len(req.Content) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "comment content cannot be empty"})
		return
	}
	if len(req.Content) > 5000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "comment content exceeds maximum length of 5000 characters"})
		return
	}

	// Create the comment
	comment, err := h.comments.Create(r.Context(), experimentID, user.SubjectID, user.DisplayName, req.Content, req.ParentID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, comment)
}

// ListComments handles GET /api/v1/experiments/:experimentID/comments
func (h *CommentHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	// Get experiment ID from URL
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	// Parse pagination parameters
	page := 1
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	perPage := 20
	if perPageStr := r.URL.Query().Get("per_page"); perPageStr != "" {
		if pp, err := strconv.Atoi(perPageStr); err == nil && pp > 0 && pp <= 100 {
			perPage = pp
		}
	}

	// Get comments
	comments, total, err := h.comments.ListByExperiment(r.Context(), experimentID, page, perPage)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if comments == nil {
		comments = []domain.Comment{}
	}

	// Return response with pagination metadata
	response := map[string]interface{}{
		"comments": comments,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	}
	writeJSON(w, http.StatusOK, response)
}

// DeleteComment handles DELETE /api/v1/experiments/:experimentID/comments/:commentID
func (h *CommentHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Get comment ID from URL
	commentID, err := uuid.Parse(chi.URLParam(r, "commentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid comment ID"})
		return
	}

	// Soft delete the comment
	if err := h.comments.SoftDelete(r.Context(), commentID, user.SubjectID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusNoContent, nil)
}
