package tasks

import (
	"errors"
	"net/http"
	"strconv"
	"time"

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

type CreateTaskRequest struct {
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`
	Priority    *string    `json:"priority"`
	AssigneeID  *string    `json:"assignee_id"`
	DueDate     *time.Time `json:"due_date"`
}

type UpdateTaskRequest struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`
	Priority    *string    `json:"priority"`
	AssigneeID  *string    `json:"assignee_id"`
	DueDate     *time.Time `json:"due_date"`

	// Explicit "clear to NULL" flags. Set to true to unassign the task or
	// clear its due date. Necessary because JSON's null and missing field
	// collapse in Go's default decoder, so we can't tell the difference.
	Unassign     bool `json:"unassign"`
	ClearDueDate bool `json:"clear_due_date"`
}

// ---- Response DTOs ----

type Pagination struct {
	Page  int32 `json:"page"`
	Limit int32 `json:"limit"`
	Total int64 `json:"total"`
}

type PaginatedTasksResponse struct {
	Tasks      []gen.Task `json:"tasks"`
	Pagination Pagination `json:"pagination"`
}

// ---- Handlers ----

// List handles GET /projects/:id/tasks with optional status and assignee filters.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	projectID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	filters, ok := parseListFilters(w, r)
	if !ok {
		return
	}

	page, limit := parsePagination(r, 50, 100)

	result, err := h.svc.List(r.Context(), projectID, userID, filters, page, limit)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, PaginatedTasksResponse{
		Tasks: result.Tasks,
		Pagination: Pagination{
			Page:  page,
			Limit: limit,
			Total: result.Total,
		},
	})
}

// Create handles POST /projects/:id/tasks.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	projectID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	var req CreateTaskRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.BadRequest(w, "invalid request body")
		return
	}

	fields := map[string]string{}
	if msg := httpx.ValidateRequired(req.Title); msg != "" {
		fields["title"] = msg
	} else if msg := httpx.ValidateMaxLength(req.Title, 200); msg != "" {
		fields["title"] = msg
	}
	if req.Description != nil {
		if msg := httpx.ValidateMaxLength(*req.Description, 10000); msg != "" {
			fields["description"] = msg
		}
	}

	status, statusErr := parseTaskStatus(req.Status)
	if statusErr != "" {
		fields["status"] = statusErr
	}
	priority, priorityErr := parseTaskPriority(req.Priority)
	if priorityErr != "" {
		fields["priority"] = priorityErr
	}

	var assigneeID *uuid.UUID
	if req.AssigneeID != nil {
		id, msg := httpx.ParseUUID(*req.AssigneeID)
		if msg != "" {
			fields["assignee_id"] = msg
		} else {
			assigneeID = &id
		}
	}

	if len(fields) > 0 {
		httpx.RespondValidationError(w, fields)
		return
	}

	task, err := h.svc.Create(r.Context(), projectID, userID, CreateInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		Priority:    priority,
		AssigneeID:  assigneeID,
		DueDate:     req.DueDate,
	})
	if err != nil {
		handleServiceError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusCreated, task)
}

// Update handles PATCH /tasks/:id.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	taskID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	var req UpdateTaskRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.BadRequest(w, "invalid request body")
		return
	}

	fields := map[string]string{}
	if req.Title != nil {
		if msg := httpx.ValidateRequired(*req.Title); msg != "" {
			fields["title"] = msg
		} else if msg := httpx.ValidateMaxLength(*req.Title, 200); msg != "" {
			fields["title"] = msg
		}
	}
	if req.Description != nil {
		if msg := httpx.ValidateMaxLength(*req.Description, 10000); msg != "" {
			fields["description"] = msg
		}
	}

	status, statusErr := parseTaskStatus(req.Status)
	if statusErr != "" {
		fields["status"] = statusErr
	}
	priority, priorityErr := parseTaskPriority(req.Priority)
	if priorityErr != "" {
		fields["priority"] = priorityErr
	}

	var assigneeID *uuid.UUID
	if req.AssigneeID != nil {
		id, msg := httpx.ParseUUID(*req.AssigneeID)
		if msg != "" {
			fields["assignee_id"] = msg
		} else {
			assigneeID = &id
		}
	}

	if len(fields) > 0 {
		httpx.RespondValidationError(w, fields)
		return
	}

	task, err := h.svc.Update(r.Context(), taskID, userID, UpdateInput{
		Title:         req.Title,
		Description:   req.Description,
		Status:        status,
		Priority:      priority,
		AssigneeID:    assigneeID,
		ClearAssignee: req.Unassign,
		DueDate:       req.DueDate,
		ClearDueDate:  req.ClearDueDate,
	})
	if err != nil {
		handleServiceError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, task)
}

// Delete handles DELETE /tasks/:id.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := auth.MustUserID(r.Context())

	taskID, ok := parsePathUUID(w, r, "id")
	if !ok {
		return
	}

	if err := h.svc.Delete(r.Context(), taskID, userID); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ---- parsing helpers ----

func parsePathUUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, msg := httpx.ParseUUID(chi.URLParam(r, name))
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

func parseListFilters(w http.ResponseWriter, r *http.Request) (ListFilters, bool) {
	filters := ListFilters{}
	q := r.URL.Query()

	if s := q.Get("status"); s != "" {
		status, msg := parseTaskStatus(&s)
		if msg != "" {
			httpx.RespondValidationError(w, map[string]string{"status": msg})
			return ListFilters{}, false
		}
		filters.Status = status
	}

	if a := q.Get("assignee"); a != "" {
		id, msg := httpx.ParseUUID(a)
		if msg != "" {
			httpx.RespondValidationError(w, map[string]string{"assignee": msg})
			return ListFilters{}, false
		}
		filters.AssigneeID = &id
	}

	return filters, true
}

func parseTaskStatus(raw *string) (*gen.TaskStatus, string) {
	if raw == nil {
		return nil, ""
	}
	switch *raw {
	case "todo":
		s := gen.TaskStatusTodo
		return &s, ""
	case "in_progress":
		s := gen.TaskStatusInProgress
		return &s, ""
	case "done":
		s := gen.TaskStatusDone
		return &s, ""
	default:
		return nil, "must be one of: todo, in_progress, done"
	}
}

func parseTaskPriority(raw *string) (*gen.TaskPriority, string) {
	if raw == nil {
		return nil, ""
	}
	switch *raw {
	case "low":
		p := gen.TaskPriorityLow
		return &p, ""
	case "medium":
		p := gen.TaskPriorityMedium
		return &p, ""
	case "high":
		p := gen.TaskPriorityHigh
		return &p, ""
	default:
		return nil, "must be one of: low, medium, high"
	}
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
