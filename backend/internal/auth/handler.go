package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/anoniket/taskflow/backend/internal/db/gen"
	"github.com/anoniket/taskflow/backend/internal/httpx"
)

// Handler wires HTTP requests to the auth service.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// ---- Request and response DTOs ----

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

// toUserResponse strips PasswordHash from the DB row before returning to client.
func toUserResponse(u *gen.User) UserResponse {
	return UserResponse{
		ID:        u.ID.String(),
		Name:      u.Name,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
	}
}

// ---- Handlers ----

// Register handles POST /auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.BadRequest(w, "invalid request body")
		return
	}

	fields := map[string]string{}
	if msg := httpx.ValidateRequired(req.Name); msg != "" {
		fields["name"] = msg
	} else if msg := httpx.ValidateMaxLength(req.Name, 100); msg != "" {
		fields["name"] = msg
	}
	if msg := httpx.ValidateEmail(req.Email); msg != "" {
		fields["email"] = msg
	} else if msg := httpx.ValidateMaxLength(req.Email, 255); msg != "" {
		fields["email"] = msg
	}
	if msg := httpx.ValidateMinLength(req.Password, 8); msg != "" {
		fields["password"] = "must be at least 8 characters"
	} else if msg := httpx.ValidateMaxLength(req.Password, 128); msg != "" {
		fields["password"] = msg
	}
	if len(fields) > 0 {
		httpx.RespondValidationError(w, fields)
		return
	}

	user, token, err := h.svc.Register(r.Context(), RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			httpx.RespondValidationError(w, map[string]string{"email": "already registered"})
			return
		}
		httpx.InternalError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusCreated, AuthResponse{
		Token: token,
		User:  toUserResponse(user),
	})
}

// Login handles POST /auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.BadRequest(w, "invalid request body")
		return
	}

	fields := map[string]string{}
	if msg := httpx.ValidateRequired(req.Email); msg != "" {
		fields["email"] = msg
	}
	if msg := httpx.ValidateRequired(req.Password); msg != "" {
		fields["password"] = msg
	}
	if len(fields) > 0 {
		httpx.RespondValidationError(w, fields)
		return
	}

	user, token, err := h.svc.Login(r.Context(), LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			httpx.InvalidCredentials(w)
			return
		}
		httpx.InternalError(w, err)
		return
	}

	httpx.RespondJSON(w, http.StatusOK, AuthResponse{
		Token: token,
		User:  toUserResponse(user),
	})
}
