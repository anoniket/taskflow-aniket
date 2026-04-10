package users

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anoniket/taskflow/backend/internal/db/gen"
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

// List returns minimal user info (id, name, email, created_at). Passwords
// are never exposed because the SQL query explicitly selects only safe fields.
func (s *Service) List(ctx context.Context) ([]gen.ListUsersRow, error) {
	return s.queries.ListUsers(ctx)
}
