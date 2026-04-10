package projects

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anoniket/taskflow/backend/internal/db/gen"
)

// Errors returned by the projects service, mapped to HTTP responses by the handler.
var (
	ErrNotFound  = errors.New("project not found")
	ErrForbidden = errors.New("not authorized for this project")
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

// ---- List ----

type ListResult struct {
	Projects []gen.Project
	Total    int64
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, page, limit int32) (*ListResult, error) {
	offset := (page - 1) * limit

	projects, err := s.queries.ListMyProjects(ctx, gen.ListMyProjectsParams{
		AssigneeID: &userID, // sqlc inferred this as *uuid.UUID because the column is nullable,
		Limit:      limit,   // but we always pass a non-nil pointer (the authenticated user).
		Offset:     offset,
	})
	if err != nil {
		return nil, err
	}

	total, err := s.queries.CountMyProjects(ctx, &userID)
	if err != nil {
		return nil, err
	}

	return &ListResult{
		Projects: projects,
		Total:    total,
	}, nil
}

// ---- Create ----

type CreateInput struct {
	Name        string
	Description *string
}

func (s *Service) Create(ctx context.Context, ownerID uuid.UUID, in CreateInput) (*gen.Project, error) {
	project, err := s.queries.CreateProject(ctx, gen.CreateProjectParams{
		Name:        in.Name,
		Description: in.Description,
		OwnerID:     ownerID,
	})
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// ---- Get with tasks ----

type ProjectWithTasks struct {
	Project gen.Project
	Tasks   []gen.Task
}

func (s *Service) GetWithTasks(ctx context.Context, projectID, userID uuid.UUID) (*ProjectWithTasks, error) {
	// Check visibility first so we return 403 vs 404 correctly.
	hasVis, err := s.queries.HasProjectVisibility(ctx, gen.HasProjectVisibilityParams{
		ID:         projectID,
		AssigneeID: &userID,
	})
	if err != nil {
		return nil, err
	}

	project, err := s.queries.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if !hasVis {
		return nil, ErrForbidden
	}

	tasks, err := s.queries.GetProjectTasks(ctx, projectID)
	if err != nil {
		return nil, err
	}

	return &ProjectWithTasks{
		Project: project,
		Tasks:   tasks,
	}, nil
}

// ---- Update (owner only) ----

type UpdateInput struct {
	Name        *string
	Description *string
}

func (s *Service) Update(ctx context.Context, projectID, userID uuid.UUID, in UpdateInput) (*gen.Project, error) {
	// Must exist and caller must be owner.
	existing, err := s.queries.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if existing.OwnerID != userID {
		return nil, ErrForbidden
	}

	updated, err := s.queries.UpdateProject(ctx, gen.UpdateProjectParams{
		ID:          projectID,
		Name:        in.Name,
		Description: in.Description,
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// ---- Delete (owner only, cascades to tasks) ----

func (s *Service) Delete(ctx context.Context, projectID, userID uuid.UUID) error {
	existing, err := s.queries.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if existing.OwnerID != userID {
		return ErrForbidden
	}
	return s.queries.DeleteProject(ctx, projectID)
}

// ---- Stats (bonus endpoint, visibility check) ----

type StatsResult struct {
	ProjectID  uuid.UUID            `json:"project_id"`
	ByStatus   map[string]int64     `json:"by_status"`
	ByAssignee []AssigneeStatsEntry `json:"by_assignee"`
}

type AssigneeStatsEntry struct {
	AssigneeID   *uuid.UUID `json:"assignee_id"`
	AssigneeName *string    `json:"assignee_name"`
	Count        int64      `json:"count"`
}

func (s *Service) Stats(ctx context.Context, projectID, userID uuid.UUID) (*StatsResult, error) {
	// Must exist
	if _, err := s.queries.GetProjectByID(ctx, projectID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// Must be visible (same rule as GetWithTasks)
	hasVis, err := s.queries.HasProjectVisibility(ctx, gen.HasProjectVisibilityParams{
		ID:         projectID,
		AssigneeID: &userID,
	})
	if err != nil {
		return nil, err
	}
	if !hasVis {
		return nil, ErrForbidden
	}

	statusRows, err := s.queries.GetProjectTaskStatusCounts(ctx, projectID)
	if err != nil {
		return nil, err
	}
	byStatus := map[string]int64{
		"todo":        0,
		"in_progress": 0,
		"done":        0,
	}
	for _, row := range statusRows {
		byStatus[row.Status] = row.Count
	}

	assigneeRows, err := s.queries.GetProjectAssigneeCounts(ctx, projectID)
	if err != nil {
		return nil, err
	}
	byAssignee := make([]AssigneeStatsEntry, 0, len(assigneeRows))
	for _, row := range assigneeRows {
		byAssignee = append(byAssignee, AssigneeStatsEntry{
			AssigneeID:   row.AssigneeID,
			AssigneeName: row.AssigneeName,
			Count:        row.Count,
		})
	}

	return &StatsResult{
		ProjectID:  projectID,
		ByStatus:   byStatus,
		ByAssignee: byAssignee,
	}, nil
}
