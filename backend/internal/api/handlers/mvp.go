package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/szaher/designs/aiexphub/backend/internal/api/middleware"
	"github.com/szaher/designs/aiexphub/backend/internal/domain"
	"github.com/szaher/designs/aiexphub/backend/internal/service"
)

// MVPHandler handles MVP feature item API endpoints
type MVPHandler struct {
	mvp *service.MVPService
}

// NewMVPHandler creates a new MVP handler
func NewMVPHandler(mvp *service.MVPService) *MVPHandler {
	return &MVPHandler{
		mvp: mvp,
	}
}

// CreateItemRequest represents the request body for creating an MVP feature item
type CreateItemRequest struct {
	Name               string `json:"name"`
	Description        string `json:"description,omitempty"`
	Priority           string `json:"priority"`
	AcceptanceCriteria string `json:"acceptance_criteria,omitempty"`
	IsInScope          bool   `json:"is_in_scope"`
	SortOrder          int    `json:"sort_order"`
}

// UpdateItemRequest represents the request body for updating an MVP feature item
type UpdateItemRequest struct {
	Name               *string `json:"name,omitempty"`
	Description        *string `json:"description,omitempty"`
	Priority           *string `json:"priority,omitempty"`
	AcceptanceCriteria *string `json:"acceptance_criteria,omitempty"`
	IsCompleted        *bool   `json:"is_completed,omitempty"`
	IsInScope          *bool   `json:"is_in_scope,omitempty"`
	SortOrder          *int    `json:"sort_order,omitempty"`
}

// CreateItem handles POST /api/v1/experiments/:experimentID/mvp-items
func (h *MVPHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	_, ok := middleware.UserFromContext(r.Context())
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
	var req CreateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	// Validate required fields
	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}

	if req.Priority == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "priority is required"})
		return
	}

	// Create the MVP feature item
	item := &domain.MVPFeatureItem{
		ExperimentID:       experimentID,
		Name:               req.Name,
		Description:        req.Description,
		Priority:           req.Priority,
		AcceptanceCriteria: req.AcceptanceCriteria,
		IsCompleted:        false,
		IsInScope:          req.IsInScope,
		SortOrder:          req.SortOrder,
	}

	createdItem, err := h.mvp.Create(r.Context(), item)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, createdItem)
}

// ListItems handles GET /api/v1/experiments/:experimentID/mvp-items
func (h *MVPHandler) ListItems(w http.ResponseWriter, r *http.Request) {
	// Get experiment ID from URL
	experimentID, err := uuid.Parse(chi.URLParam(r, "experimentID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid experiment ID"})
		return
	}

	// Get items and summary
	items, summary, err := h.mvp.List(r.Context(), experimentID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if items == nil {
		items = []domain.MVPFeatureItem{}
	}

	// Return response with items and summary
	response := map[string]interface{}{
		"items":   items,
		"summary": summary,
	}
	writeJSON(w, http.StatusOK, response)
}

// UpdateItem handles PATCH /api/v1/experiments/:experimentID/mvp-items/:itemID
func (h *MVPHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	_, ok := middleware.UserFromContext(r.Context())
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

	// Get item ID from URL
	itemID, err := uuid.Parse(chi.URLParam(r, "itemID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid item ID"})
		return
	}

	// Parse request body
	var req UpdateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	// Convert to partial update
	partialUpdate := &service.MVPPartialUpdate{
		Name:               req.Name,
		Description:        req.Description,
		Priority:           req.Priority,
		AcceptanceCriteria: req.AcceptanceCriteria,
		IsCompleted:        req.IsCompleted,
		IsInScope:          req.IsInScope,
		SortOrder:          req.SortOrder,
	}

	// Update the item (service will handle getting existing item and merging)
	updatedItem, err := h.mvp.UpdatePartial(r.Context(), experimentID, itemID, partialUpdate)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, updatedItem)
}

// DeleteItem handles DELETE /api/v1/experiments/:experimentID/mvp-items/:itemID
func (h *MVPHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	// Get user from context
	_, ok := middleware.UserFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	// Get item ID from URL
	itemID, err := uuid.Parse(chi.URLParam(r, "itemID"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid item ID"})
		return
	}

	// Delete the item
	if err := h.mvp.Delete(r.Context(), itemID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
