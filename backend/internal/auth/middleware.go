package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/anoniket/taskflow/backend/internal/config"
	"github.com/anoniket/taskflow/backend/internal/httpx"
)

type ctxKey string

const (
	ctxUserID ctxKey = "auth.user_id"
	ctxEmail  ctxKey = "auth.email"
)

// Authenticator returns a chi-compatible middleware that enforces a valid
// JWT Bearer token. On failure it responds with 401 unauthorized and halts
// the chain. On success it injects the authenticated user's ID and email
// into the request context.
//
// Per PRD AC-X.1 and AC-X.2, missing/invalid/expired tokens return 401,
// NOT 403. 403 is reserved for authorization failures further down.
func Authenticator(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				httpx.Unauthorized(w)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
				httpx.Unauthorized(w)
				return
			}

			claims, err := ParseToken(cfg, parts[1])
			if err != nil {
				httpx.Unauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), ctxUserID, claims.UserID)
			ctx = context.WithValue(ctx, ctxEmail, claims.Email)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserFromContext extracts the authenticated user's ID and email from the
// request context. Returns ok=false if the context doesn't carry them, which
// indicates the handler was mounted outside the Authenticator middleware.
func UserFromContext(ctx context.Context) (userID uuid.UUID, email string, ok bool) {
	userID, ok1 := ctx.Value(ctxUserID).(uuid.UUID)
	email, ok2 := ctx.Value(ctxEmail).(string)
	return userID, email, ok1 && ok2
}

// MustUserID panics if the context doesn't carry an authenticated user ID.
// Use this in handlers that MUST run behind Authenticator — it's a programming
// error for them to be called without auth, not a user error.
func MustUserID(ctx context.Context) uuid.UUID {
	id, _, ok := UserFromContext(ctx)
	if !ok {
		panic("auth.MustUserID: no authenticated user in context")
	}
	return id
}
