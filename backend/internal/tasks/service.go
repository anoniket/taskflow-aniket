package tasks

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anoniket/taskflow/backend/internal/db/gen"
)

var (
	ErrNotFound  = errors.New("task not found")
	ErrForbidden = errors.New("not authorized for this task")
)

type Service struct {
	pool    *pgxpool.Pool
	queries *gen.Queries
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		pool:    pool,
		queries: gen.New(pool),
	}
}

// ---- List (with filters and pagination) ----

type ListFilters struct {
	Status     *gen.TaskStatus
	AssigneeID *uuid.UUID
}

type ListResult struct {
	Tasks []gen.Task
	Total int64
}

func (s *Service) List(
	ctx context.Context,
	projectID, userID uuid.UUID,
	filters ListFilters,
	page, limit int32,
) (*ListResult, error) {
	// First check the project exists AND the user can see it.
	if err := s.ensureProjectVisible(ctx, projectID, userID); err != nil {
		return nil, err
	}

	offset := (page - 1) * limit

	status := gen.NullTaskStatus{}
	if filters.Status != nil {
		status = gen.NullTaskStatus{TaskStatus: *filters.Status, Valid: true}
	}

	listTasks, err := s.queries.ListTasksByProject(ctx, gen.ListTasksByProjectParams{
		ProjectID:  projectID,
		Status:     status,
		AssigneeID: filters.AssigneeID,
		Lim:        limit,
		Off:        offset,
	})
	if err != nil {
		return nil, err
	}

	total, err := s.queries.CountTasksByProject(ctx, gen.CountTasksByProjectParams{
		ProjectID:  projectID,
		Status:     status,
		AssigneeID: filters.AssigneeID,
	})
	if err != nil {
		return nil, err
	}

	return &ListResult{
		Tasks: listTasks,
		Total: total,
	}, nil
}

// ---- Create (caller must have project visibility, creator = caller) ----

type CreateInput struct {
	Title       string
	Description *string
	Status      *gen.TaskStatus
	Priority    *gen.TaskPriority
	AssigneeID  *uuid.UUID
	DueDate     *time.Time
}

func (s *Service) Create(
	ctx context.Context,
	projectID, creatorID uuid.UUID,
	in CreateInput,
) (*gen.Task, error) {
	if err := s.ensureProjectVisible(ctx, projectID, creatorID); err != nil {
		return nil, err
	}

	status := gen.TaskStatusTodo
	if in.Status != nil {
		status = *in.Status
	}
	priority := gen.TaskPriorityMedium
	if in.Priority != nil {
		priority = *in.Priority
	}

	task, err := s.queries.CreateTask(ctx, gen.CreateTaskParams{
		Title:       in.Title,
		Description: in.Description,
		Status:      status,
		Priority:    priority,
		ProjectID:   projectID,
		AssigneeID:  in.AssigneeID,
		CreatorID:   creatorID,
		DueDate:     in.DueDate,
	})
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// ---- Update (PATCH authorization per PRD AC-4.4) ----

type UpdateInput struct {
	Title       *string
	Description *string
	Status      *gen.TaskStatus
	Priority    *gen.TaskPriority
	AssigneeID  *uuid.UUID
	DueDate     *time.Time

	// Clear flags let the caller explicitly set nullable fields to NULL.
	// Needed because Go's default JSON decoder collapses 'field absent' and
	// 'field: null' into the same nil pointer, so we can't distinguish them
	// from the request body alone. The frontend sets these to true when the
	// user picks "Unassigned" or clears a due date in the task dialog.
	ClearAssignee bool
	ClearDueDate  bool
}

func (s *Service) Update(
	ctx context.Context,
	taskID, userID uuid.UUID,
	in UpdateInput,
) (*gen.Task, error) {
	task, err := s.queries.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// AC-4.4: any user with visibility to the parent project can PATCH.
	if err := s.ensureProjectVisible(ctx, task.ProjectID, userID); err != nil {
		return nil, err
	}

	status := gen.NullTaskStatus{}
	if in.Status != nil {
		status = gen.NullTaskStatus{TaskStatus: *in.Status, Valid: true}
	}
	priority := gen.NullTaskPriority{}
	if in.Priority != nil {
		priority = gen.NullTaskPriority{TaskPriority: *in.Priority, Valid: true}
	}

	updated, err := s.queries.UpdateTask(ctx, gen.UpdateTaskParams{
		ID:            taskID,
		Title:         in.Title,
		Description:   in.Description,
		Status:        status,
		Priority:      priority,
		ClearAssignee: in.ClearAssignee,
		AssigneeID:    in.AssigneeID,
		ClearDueDate:  in.ClearDueDate,
		DueDate:       in.DueDate,
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- Delete (project owner OR task creator, per PRD AC-4.3) ----

func (s *Service) Delete(ctx context.Context, taskID, userID uuid.UUID) error {
	task, err := s.queries.GetTaskByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	// Task creator can always delete.
	if task.CreatorID == userID {
		return s.queries.DeleteTask(ctx, taskID)
	}

	// Otherwise the project owner can delete.
	project, err := s.queries.GetProjectByID(ctx, task.ProjectID)
	if err != nil {
		return err
	}
	if project.OwnerID != userID {
		return ErrForbidden
	}

	return s.queries.DeleteTask(ctx, taskID)
}

// ---- helpers ----

// ensureProjectVisible returns ErrNotFound if the project doesn't exist or
// ErrForbidden if it exists but the user has no visibility to it.
func (s *Service) ensureProjectVisible(ctx context.Context, projectID, userID uuid.UUID) error {
	if _, err := s.queries.GetProjectByID(ctx, projectID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	hasVis, err := s.queries.HasProjectVisibility(ctx, gen.HasProjectVisibilityParams{
		ID:         projectID,
		AssigneeID: &userID,
	})
	if err != nil {
		return err
	}
	if !hasVis {
		return ErrForbidden
	}
	return nil
}
