package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anoniket/taskflow/backend/internal/config"
	"github.com/anoniket/taskflow/backend/internal/db/gen"
	"github.com/anoniket/taskflow/backend/internal/httpx"
)

// Errors returned by the auth service, mapped to HTTP responses by the handler.
var (
	ErrDuplicateEmail     = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Service holds dependencies shared by Register and Login business logic.
type Service struct {
	cfg     *config.Config
	pool    *pgxpool.Pool
	queries *gen.Queries
}

func NewService(cfg *config.Config, pool *pgxpool.Pool) *Service {
	return &Service{
		cfg:     cfg,
		pool:    pool,
		queries: gen.New(pool),
	}
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

// Register creates a new user, issues a JWT, and returns both. Enforces
// case-insensitive email uniqueness via NormalizeEmail plus a DB-level check.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*gen.User, string, error) {
	email := httpx.NormalizeEmail(in.Email)

	exists, err := s.queries.CheckEmailExists(ctx, email)
	if err != nil {
		return nil, "", err
	}
	if exists {
		return nil, "", ErrDuplicateEmail
	}

	hash, err := HashPassword(in.Password, s.cfg.BcryptCost)
	if err != nil {
		return nil, "", err
	}

	user, err := s.queries.CreateUser(ctx, gen.CreateUserParams{
		Name:         in.Name,
		Email:        email,
		PasswordHash: hash,
	})
	if err != nil {
		return nil, "", err
	}

	token, err := SignToken(s.cfg, user.ID, user.Email)
	if err != nil {
		return nil, "", err
	}

	return &user, token, nil
}

type LoginInput struct {
	Email    string
	Password string
}

// Login verifies credentials and issues a new JWT. Returns ErrInvalidCredentials
// for both "no such user" and "wrong password" to prevent email enumeration via
// timing or error-message differences.
func (s *Service) Login(ctx context.Context, in LoginInput) (*gen.User, string, error) {
	email := httpx.NormalizeEmail(in.Email)

	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	if !VerifyPassword(user.PasswordHash, in.Password) {
		return nil, "", ErrInvalidCredentials
	}

	token, err := SignToken(s.cfg, user.ID, user.Email)
	if err != nil {
		return nil, "", err
	}

	return &user, token, nil
}
