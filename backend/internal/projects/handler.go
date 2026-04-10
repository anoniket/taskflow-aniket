package projects

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/anoniket/taskflow/backend/internal/auth"
	"github.com/anoniket/taskflow/backend/internal/db/gen"
	"github.com/anoniket/taskflow/backend/internal/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ---- Request DTOs ----

type CreateProjectRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type UpdateProjectRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// ---- Response DTOs (using gen types directly where possible) ----

type Pagination struct {
	Page  int32 `json:"page"`
	Limit int32 `json:"limit"`
	Total int64 `json:"total"`
}

type PaginatedProjectsResponse struct {
	Projects   []gen.Project `json:"projects"`
	Pagination Pagination    `json:"pagination"`
}

type ProjectWithTasksResponse struct {
	gen.Project
	Tasks []gen.Task `json:"tasks"`
}

// ---- Handlers ----

// List handles GET /projects with pagination.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	page, limit := parsePagination(r, 20, 100)

	result, err := h.svc.List(r.Context(), userID, page, limit)
	if err != nil {
		httpx.InternalError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, PaginatedProjectsResponse{
		Projects: result.Projects,
		Pagination: Pagination{
			Page:  page,
			Limit: limit,
			Total: result.Total,
		},
	})
}

// Create handles POST /projects.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	var req CreateProjectRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.BadRequest(w, "invalid request body")
		return
	}

	fields := map[string]string{}
	if msg := httpx.ValidateRequired(req.Name); msg != "" {
		fields["name"] = msg
	} else if msg := httpx.ValidateMaxLength(req.Name, 200); msg != "" {
		fields["name"] = msg
	}
	if req.Description != nil {
		if msg := httpx.ValidateMaxLength(*req.Description, 10000); msg != "" {
			fields["description"] = msg
		}
	}
	if len(fields) > 0 {
		httpx.RespondValidationError(w, fields)
		return
	}

	project, err := h.svc.Create(r.Context(), userID, CreateInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		httpx.InternalError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusCreated, project)
}

// Get handles GET /projects/:id (includes tasks inline).
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	projectID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	result, err := h.svc.GetWithTasks(r.Context(), projectID, userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, ProjectWithTasksResponse{
		Project: result.Project,
		Tasks:   result.Tasks,
	})
}

// Update handles PATCH /projects/:id (owner only).
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	projectID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	var req UpdateProjectRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.BadRequest(w, "invalid request body")
		return
	}

	fields := map[string]string{}
	if req.Name != nil {
		if msg := httpx.ValidateRequired(*req.Name); msg != "" {
			fields["name"] = msg
		} else if msg := httpx.ValidateMaxLength(*req.Name, 200); msg != "" {
			fields["name"] = msg
		}
	}
	if req.Description != nil {
		if msg := httpx.ValidateMaxLength(*req.Description, 10000); msg != "" {
			fields["description"] = msg
		}
	}
	if len(fields) > 0 {
		httpx.RespondValidationError(w, fields)
		return
	}

	project, err := h.svc.Update(r.Context(), projectID, userID, UpdateInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		handleServiceError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, project)
}

// Delete handles DELETE /projects/:id (owner only, cascades to tasks).
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	projectID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	if err := h.svc.Delete(r.Context(), projectID, userID); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Stats handles GET /projects/:id/stats (bonus endpoint).
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	projectID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	stats, err := h.svc.Stats(r.Context(), projectID, userID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, stats)
}

// ---- helpers ----

func parsePathUUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	raw := chi.URLParam(r, name)
	id, msg := httpx.ParseUUID(raw)
	if msg != "" {
		httpx.RespondValidationError(w, map[string]string{name: msg})
		return uuid.Nil, false
	}
	return id, true
}

func parsePagination(r *http.Request, defaultLimit, maxLimit int32) (page, limit int32) {
	page = 1
	limit = defaultLimit

	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v >= 1 {
			page = int32(v)
		}
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v >= 1 && int32(v) <= maxLimit {
			limit = int32(v)
		}
	}
	return page, limit
}

func handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.NotFound(w)
	case errors.Is(err, ErrForbidden):
		httpx.Forbidden(w)
	default:
		httpx.InternalError(w, err)
	}
}
