// Package server wires the chi router with all TaskFlow routes and middleware.
// Lives in its own package (not httpx) because router construction depends on
// both httpx (request logger) and auth (JWT middleware), while auth depends
// on httpx for error responses — putting the router in httpx would create
// an import cycle.
package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anoniket/taskflow/backend/internal/auth"
	"github.com/anoniket/taskflow/backend/internal/config"
	"github.com/anoniket/taskflow/backend/internal/httpx"
	"github.com/anoniket/taskflow/backend/internal/projects"
	"github.com/anoniket/taskflow/backend/internal/tasks"
	"github.com/anoniket/taskflow/backend/internal/users"
)

// NewRouter builds the full chi router with middleware, all routes registered
// under /api/v1, and a root-level /health endpoint. Services are constructed
// here so main.go remains tiny.
func NewRouter(cfg *config.Config, pool *pgxpool.Pool) http.Handler {
	r := chi.NewRouter()

	// Middleware stack in order:
	//   RequestID     — attach X-Request-ID header for log correlation
	//   RealIP        — pick up X-Forwarded-For from trusted proxies
	//   Recoverer     — catch panics, return 500, log the stack
	//   RequestLogger — our slog-based structured access log
	//   CORS          — permissive in dev; restrict via env in prod
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(httpx.RequestLogger)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Unversioned health endpoint at the root, used by docker-compose healthcheck.
	r.Get("/health", healthHandler)

	// Construct services and handlers once, wire them into the routes below.
	authSvc := auth.NewService(cfg, pool)
	authH := auth.NewHandler(authSvc)

	projSvc := projects.NewService(pool)
	projH := projects.NewHandler(projSvc)

	taskSvc := tasks.NewService(pool)
	taskH := tasks.NewHandler(taskSvc)

	userSvc := users.NewService(pool)
	userH := users.NewHandler(userSvc)

	// Versioned API under /api/v1. Flat route definitions to avoid trailing-slash
	// quirks from nested r.Route calls.
	r.Route("/api/v1", func(r chi.Router) {
		// Public endpoints (no auth)
		r.Post("/auth/register", authH.Register)
		r.Post("/auth/login", authH.Login)

		// Protected endpoints — all require a valid Bearer JWT.
		r.Group(func(r chi.Router) {
			r.Use(auth.Authenticator(cfg))

			r.Get("/users", userH.List)

			r.Get("/projects", projH.List)
			r.Post("/projects", projH.Create)
			r.Get("/projects/{id}", projH.Get)
			r.Patch("/projects/{id}", projH.Update)
			r.Delete("/projects/{id}", projH.Delete)
			r.Get("/projects/{id}/stats", projH.Stats)

			r.Get("/projects/{id}/tasks", taskH.List)
			r.Post("/projects/{id}/tasks", taskH.Create)

			r.Patch("/tasks/{id}", taskH.Update)
			r.Delete("/tasks/{id}", taskH.Delete)
		})
	})

	return r
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
