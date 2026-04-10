package users

import (
	"net/http"

	"github.com/anoniket/taskflow/backend/internal/db/gen"
	"github.com/anoniket/taskflow/backend/internal/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type ListResponse struct {
	Users []gen.ListUsersRow `json:"users"`
}

// List handles GET /users. Returns all registered users with minimal fields
// for the frontend's task assignee picker. Scope addition — not in the
// original spec, documented in docs/PRD.md as AC-3.2.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.List(r.Context())
	if err != nil {
		httpx.InternalError(w, err)
		return
	}
	httpx.RespondJSON(w, http.StatusOK, ListResponse{Users: users})
}
