# TaskFlow

> A minimal, focused task management app — full-stack take-home build.

Users register, create projects, and assign tasks to themselves or other registered users. Tasks flow through three statuses (`todo`, `in_progress`, `done`) with a priority level and an optional due date. The scope is deliberately small so the focus is on correctness, polish, and defensible architectural decisions rather than feature breadth.

---

## Overview

TaskFlow is a small full-stack web application built as a take-home engineering assignment. It demonstrates real authentication (bcrypt + JWT), a relational data model with proper foreign keys and cascades, a RESTful API with strict error-shape conventions, a polished React frontend with optimistic UI and dark mode, and a reproducible `docker compose up` developer experience.

**Tech stack.**

- **Backend:** Go 1.26 with `chi` router, `sqlc` for type-safe SQL codegen, `pgx/v5` as the Postgres driver, `golang-migrate` for real migrations, `golang-jwt/jwt` for tokens, `golang.org/x/crypto/bcrypt` for password hashing, stdlib `slog` for structured logging.
- **Frontend:** React 19 + Vite + TypeScript (strict mode) with Tailwind CSS + shadcn/ui for components, React Router for routing, TanStack Query for server state, react-hook-form + zod for forms, and `sonner` for toasts.
- **Database:** PostgreSQL 16 with real migrations, a composite index on the hot query path, and an `updated_at` trigger.
- **Infrastructure:** Docker Compose orchestrates three services (postgres, api, web). Multi-stage Dockerfile for the Go API. Everything starts with `docker compose up -d --wait`.
- **QA:** 28 Go integration tests hitting a real Postgres, a Playwright happy-path end-to-end test, and a Bruno API collection for live demos.

**Scope framing.** The assignment is deliberately tight on scope. I chose to invest effort in correctness, architecture polish, and testing rather than adding feature breadth. Things like teams, comments, real-time updates, and file attachments are explicitly out of scope — see the "What You'd Do With More Time" section below for what I'd add next.

---

## Architecture Decisions

Every decision below is a deliberate choice I can defend during the code review call. Each has a one-sentence "why."

**Language and framework choices:**

- **Go for the backend** — strict typing, great standard library, tiny production binary (~15 MB), and idiomatic concurrency for a web API.
- **`chi` router over Gin or Echo** — stdlib-compatible, minimal surface area, and the most idiomatic router in the Go community.
- **`sqlc` over an ORM** — the assignment discourages ORM magic. sqlc reads real SQL files and generates type-safe Go code. Schema changes break the compile, so drift is impossible.
- **`pgx/v5` as the driver** — the highest-performance Postgres driver for Go, with native type support and connection pooling.

**Data modeling:**

- **Real `golang-migrate` migrations** — six numbered files with matching up AND down SQL. Migrations run automatically via the API container's entrypoint before the binary starts. Not ORM auto-migrate.
- **`ON DELETE CASCADE` on `projects.owner_id` and `tasks.project_id`** — required by the spec: "Delete project and all its tasks."
- **`ON DELETE SET NULL` on `tasks.assignee_id`** — deleting a user unassigns their tasks instead of destroying them.
- **`creator_id` column on tasks** — not in the original field list in the spec, but required to enforce the spec's own "task creator can delete" rule. The creator cannot be inferred from any other column. Documented as a deliberate implementation detail derived from the authorization rule.
- **Composite index `tasks(project_id, status)`** — the hottest query pattern is "list tasks in a project filtered by status." One composite index serves both predicates in a single scan.
- **Postgres enums for `task_status` and `task_priority`** — type-safe at the DB level, compact storage, and sqlc generates Go constants automatically.

**Auth and security:**

- **JWT + Bearer middleware** — stateless auth with no session storage. HS256-signed, 24-hour expiry, `user_id` and `email` claims. JWT secret read from `.env`, never hardcoded.
- **bcrypt at cost 12** — the assignment's minimum. Passwords are hashed on register, verified on login via bcrypt's constant-time compare.
- **Email normalization** — emails are lowercased and trimmed before insert and before lookup, preventing `User@X.com` vs `user@x.com` duplicate-account bugs.
- **401 vs 403 kept semantically distinct** — the spec explicitly requires this. Missing/invalid tokens return 401; authenticated but forbidden requests return 403.

**API design:**

- **`/api/v1/` prefix** — future-proofs for versioning without runtime cost.
- **Structured error shapes** — `{"error": "..."}` for simple errors, `{"error": "validation failed", "fields": {...}}` for 400s with field-level messages that frontends can map back to form inputs.
- **Partial updates via `COALESCE(sqlc.narg(...)::type, field)`** — cleaner than maintaining separate update queries for every field combination.
- **Deliberate scope addition: `GET /users`** — not in the original spec, but implied by "assign tasks to others" since the frontend needs a list to populate the assignee dropdown. Flagged explicitly in this README and in the code comments.
- **PATCH `/tasks/:id` authorization = project visibility** — the spec is silent on PATCH authorization for tasks. I chose "any user with visibility to the parent project can PATCH" for consistency with `GET /projects` visibility rules.

**Frontend:**

- **TanStack Query for all server state** — eliminates manual `useEffect` + `fetch` boilerplate and gives us loading, error, and cache states for free.
- **Hierarchical cache keys** — `['projects', 'list', params]`, `['projects', 'detail', id]`, `['projects', projectId, 'tasks', filters]`. Mutations invalidate prefixes selectively.
- **Two hooks on the project detail page** — `useProject(id)` loads metadata via `GET /projects/:id` and uses TanStack's `select` to strip the inlined tasks array. `useProjectTasks(id, filters)` loads the filterable task list independently. This keeps filter-state cache keys clean and the optimistic update pattern correct.
- **URL-synced filter state via `useSearchParams`** — filters live in the URL, not component state, so they're shareable and survive refresh.
- **Optimistic UI on task status changes** — status updates apply immediately via `setQueriesData` across every cached filter combination for that project, with per-filter snapshot rollback on error.
- **shadcn/ui + Tailwind** — components are owned by the repo under `src/components/ui/`, not pulled from a package. Full customization, no version lock-in, built on accessible Radix primitives.
- **Dark mode via CSS variables + class toggle** — a `.dark` class on `<html>` swaps every color via CSS variables. System preference fallback + localStorage persistence, subscribed live via `matchMedia`.
- **react-hook-form + zod for every form** — consistent validation pattern across login, register, create project, create/edit task. Backend 400 `fields` map routes to individual form inputs via `form.setError`.
- **Custom `taskflow:unauthorized` event** — the API client dispatches it on 401 responses; the auth context listens and logs out. Single source of truth for reacting to token expiry.

**Testing:**

- **28 Go integration tests hitting a real Postgres** — no mocks. Mocking a database for a database-heavy app produces tests that pass against the mocks but fail against reality. A `sync.Once`-backed test harness runs migrations once per test binary, truncates tables between tests.
- **One Playwright end-to-end test** — real Chromium, real network, covers the full happy path (login → create project → create task → mark done → logout). Edge cases live in the Go integration tests where they're cheaper.
- **Bruno API collection** committed at `qa/bruno/taskflow/` — every endpoint as a saved request with a post-response script that auto-saves the JWT to a collection variable. Primarily a live demo tool for the code review call.

**Docker and DevEx:**

- **Multi-stage Dockerfile for the API** — `golang:1.26-alpine` builder compiles a static binary, `alpine:3.20` runtime ships just the binary, `golang-migrate` CLI, and `psql` (~25 MB final image).
- **Entrypoint script runs migrations + seed on every start** — `pg_isready` loop waits for Postgres, then `migrate up`, then an idempotent `seed.sql` with `ON CONFLICT DO NOTHING`, then `exec /app/api` for proper SIGTERM delivery.
- **`.env.example` with every variable documented** — defaults are sensible for local development. The real `.env` is gitignored.

---

## Running Locally

Prerequisites: **Docker Desktop** (with Docker Compose). That's it. No local Go, Node, or Postgres install needed.

```bash
git clone <repo-url>
cd taskflow-aniket
cp .env.example .env
docker compose up -d --wait
```

`--wait` blocks until every service reports healthy — typically about 12 seconds on a warm machine, longer on a cold first run while Docker pulls images. When it returns, the full stack is live:

- Frontend: **http://localhost:3000**
- API: **http://localhost:8080/api/v1**
- Postgres: `localhost:5432` (for direct inspection via `docker exec`)

Open http://localhost:3000 in a browser and log in with the seeded credentials below.

### Stopping the stack

```bash
docker compose down
```

This stops and removes the containers but keeps the Postgres data volume, so any data you created is preserved for the next run. To completely wipe the database: `docker compose down -v`.

### Troubleshooting

- **Ports already in use (5432, 8080, or 3000).** Edit `.env` to change `POSTGRES_HOST_PORT`, `API_HOST_PORT`, or `WEB_HOST_PORT`. Rebuild with `docker compose up -d --wait --force-recreate`.
- **The API can't connect to Postgres.** Check logs with `docker compose logs api` — the entrypoint's `pg_isready` loop waits up to 30 seconds before timing out.

---

## Running Migrations

Migrations run **automatically** on every API container start. The entrypoint script at `backend/entrypoint.sh` executes this sequence:

1. Waits for Postgres to accept connections (`pg_isready` loop)
2. Runs `migrate -path /migrations -database $DATABASE_URL up` — applies all pending migrations
3. Runs `psql -f /seed/seed.sql` — loads the idempotent seed data (safe to re-run via `ON CONFLICT DO NOTHING`)
4. `exec /app/api` — replaces the shell with the Go binary so SIGTERM reaches it directly

**Migration files** live at `backend/migrations/`, numbered `0001` through `0006`, each with matching `.up.sql` and `.down.sql` files:

| File | Purpose |
|---|---|
| `0001_create_users` | `users` table + unique email index + `pgcrypto` extension |
| `0002_create_projects` | `projects` table with `owner_id` FK + supporting index |
| `0003_create_task_enums` | `task_status` and `task_priority` enum types |
| `0004_create_tasks` | `tasks` table with all FKs and defaults |
| `0005_create_task_indexes` | Composite index on `(project_id, status)` plus partial `assignee_id` index |
| `0006_create_updated_at_trigger` | Trigger function and `BEFORE UPDATE` trigger on `tasks` |

### Running migrations manually

For debugging or rolling back, `exec` into the running api container:

```bash
# Apply all pending up migrations
docker exec -it taskflow-api migrate -path /migrations -database "$DATABASE_URL" up

# Roll back the most recent migration
docker exec -it taskflow-api migrate -path /migrations -database "$DATABASE_URL" down 1

# Check current migration version
docker exec -it taskflow-api migrate -path /migrations -database "$DATABASE_URL" version
```

---

## Test Credentials

The database is seeded on first start with a single known user, one project, and three tasks.

```
Email:    test@example.com
Password: password123
```

After logging in you see the seeded "Website Redesign" project with three tasks:
- "Design homepage mockups" — in progress, high priority
- "Update about page copy" — to do, medium priority
- "Deploy to staging" — done, low priority

The seed script lives at `backend/seed/seed.sql` and is re-run on every container start. It's fully idempotent via `ON CONFLICT DO NOTHING`, so restarts are safe and don't overwrite any data you've created manually.

⚠️ **This credential is for development only.** In production you would rotate it, use a password manager, and never commit passwords in plaintext.

---

## API Reference

The API is served at `http://localhost:8080/api/v1`. All non-auth endpoints require `Authorization: Bearer <jwt>` with a token obtained from `/auth/login`.

| Method | Path | Description | Auth |
|---|---|---|---|
| POST | `/auth/register` | Register a new user, returns `{token, user}` | No |
| POST | `/auth/login` | Log in with email + password, returns `{token, user}` | No |
| GET | `/users` | List all users (for assignee picker) | Yes |
| GET | `/projects` | List projects the user owns or has tasks in (paginated) | Yes |
| POST | `/projects` | Create a project (current user = owner) | Yes |
| GET | `/projects/:id` | Get project with its tasks inline | Yes |
| PATCH | `/projects/:id` | Update project (owner only) | Yes |
| DELETE | `/projects/:id` | Delete project and cascade-delete its tasks (owner only) | Yes |
| GET | `/projects/:id/stats` | Task counts by status and by assignee (bonus endpoint) | Yes |
| GET | `/projects/:id/tasks` | List tasks in a project with `?status=` and `?assignee=` filters (paginated) | Yes |
| POST | `/projects/:id/tasks` | Create a task in a project | Yes |
| PATCH | `/tasks/:id` | Update task fields (partial update, project visibility required) | Yes |
| DELETE | `/tasks/:id` | Delete task (project owner OR task creator only) | Yes |

**Error responses** follow the structured shape required by the spec:

```json
// 400 validation error
{"error": "validation failed", "fields": {"email": "is required"}}

// 401 unauthorized (missing, invalid, or expired token)
{"error": "unauthorized"}

// 403 forbidden (authenticated but not permitted)
{"error": "forbidden"}

// 404 not found
{"error": "not found"}
```

### Interactive API reference: Bruno

A complete **Bruno API collection** is committed at `qa/bruno/taskflow/`. Bruno is an open-source API client (alternative to Postman) that stores collections as plain `.bru` files in git, which makes them reviewable like any other code.

To explore the API interactively, install [Bruno](https://www.usebruno.com/), open the `qa/bruno/taskflow/` folder as a collection, and click through the folders (Auth → Users → Projects → Tasks). The `Login` request auto-saves the JWT to a collection variable, so every subsequent request authenticates automatically with no manual copy-paste.

---

## What You'd Do With More Time

Honest reflection on what I prioritized, what I deliberately cut, and what I'd add next — roughly in the order I'd tackle it:

**Higher-priority additions:**

- **CI with GitHub Actions.** Run `go test -p 1 ./...` and `npx playwright test` on every pull request against a real Postgres service container. The cost is a single `.github/workflows/ci.yml` file; the benefit is that you never merge a regression. I skipped it for this take-home because it's optional in the rubric and adds complexity, but for a production repo it's table stakes.
- **Rate limiting on `/auth/login` and `/auth/register`.** Cheap to add with a per-IP sliding window. Prevents brute-force attempts in production. Not implemented here because the assignment is local-only, but I'd use `github.com/go-chi/httprate` to drop it in.
- **Auto-generate TypeScript types from the OpenAPI contract.** Currently `frontend/src/types/api.ts` is maintained by hand. Running `openapi-typescript` during the build would eliminate the maintenance burden and catch drift at compile time.
- **Refresh token flow.** Current JWTs are 24-hour, which means users stay logged in for a day with no way to invalidate a stolen token server-side. A proper implementation would use short-lived access tokens (15 min) paired with long-lived refresh tokens stored in an httpOnly cookie, with a rotation scheme on each refresh.
- **Request ID propagation from frontend to backend logs.** The backend already generates request IDs via `chi.Middleware.RequestID`. The frontend could echo that ID back via an `X-Request-ID` header on every fetch so that a single user interaction can be traced across services via grep.

**Additional testing:**

- **More integration test edge cases.** The current 28 tests cover the main paths, but I'd add tests for malformed UUIDs, extremely long field values (at the 10000-char boundary), and concurrent updates to the same task.
- **Playwright error-path tests.** One test for each error surface: wrong password, deleted project, expired token, 403 authorization.
- **Frontend unit tests via React Testing Library.** Not needed at the current component count, but once the codebase grows I'd add targeted tests for complex components like `TaskDialog` and `useUpdateTaskStatus`.

**Features I deliberately cut:**

- **Drag-and-drop task status** (via `@dnd-kit`) for a Kanban column view. Nice visually, but the effort/impact ratio wasn't worth it for a take-home.
- **Real-time updates via WebSocket or SSE.** Listed as an optional frontend bonus in the spec. I skipped it because the infrastructure cost (WebSocket server, subscription management, race conditions with REST updates) is disproportionate to the rubric points for a take-home.
- **Teams and organizations.** The assignment is single-tenant by design. Retrofitting multi-tenancy to a production app later is famously painful, which is worth noting, but for this scope it would just have been scope creep.

**Frontend polish:**

- **Code-splitting.** The current bundle is ~560 KB gzipped, which triggers Vite's "chunk larger than 500 kB" warning. Dynamic imports on the route level would drop each page to a separate chunk and get us under the threshold.
- **Screenshots in the README.** Not included here because they go stale quickly and the reviewer will see the live app anyway via `docker compose up`, but I'd add them for a polished portfolio repo.
- **Skeleton loaders instead of spinners.** Visually nicer for list views. I used spinners for speed of implementation.

**Backend polish:**

- **Request/response validation via an OpenAPI-driven middleware** (e.g., `kin-openapi`'s validator) instead of hand-written validation in each handler. Would eliminate ~100 lines of repetitive validation code.
- **Structured error types with error codes** (e.g., `auth.ErrInvalidCredentials`) instead of string-based error matching. Cleaner for the frontend to handle specific error cases.
