package projects_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/anoniket/taskflow/backend/internal/auth"
	"github.com/anoniket/taskflow/backend/internal/db/gen"
	"github.com/anoniket/taskflow/backend/internal/projects"
	"github.com/anoniket/taskflow/backend/internal/testutil"
)

// fullServer wires both auth and projects routes into one router so we can
// register users and then hit protected project endpoints with their tokens.
func fullServer(t *testing.T, pool *pgxpool.Pool) *httptest.Server {
	t.Helper()
	cfg := testutil.TestConfig(t)

	authSvc := auth.NewService(cfg, pool)
	authH := auth.NewHandler(authSvc)

	projSvc := projects.NewService(pool)
	projH := projects.NewHandler(projSvc)

	r := chi.NewRouter()
	r.Post("/auth/register", authH.Register)
	r.Post("/auth/login", authH.Login)

	r.Group(func(r chi.Router) {
		r.Use(auth.Authenticator(cfg))
		r.Get("/projects", projH.List)
		r.Post("/projects", projH.Create)
		r.Get("/projects/{id}", projH.Get)
		r.Patch("/projects/{id}", projH.Update)
		r.Delete("/projects/{id}", projH.Delete)
		r.Get("/projects/{id}/stats", projH.Stats)
	})

	return httptest.NewServer(r)
}

// registerUser creates a new user via the auth endpoint and returns (user, JWT).
func registerUser(t *testing.T, serverURL, name, email string) (auth.UserResponse, string) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{
		"name":     name,
		"email":    email,
		"password": "password123",
	})
	resp, err := http.Post(serverURL+"/auth/register", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var ar auth.AuthResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&ar))
	return ar.User, ar.Token
}

func doRequest(t *testing.T, method, url, token string, body any) *http.Response {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		require.NoError(t, err)
		rdr = bytes.NewReader(buf)
	} else {
		rdr = bytes.NewReader(nil)
	}
	req, err := http.NewRequest(method, url, rdr)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

// ---- tests ----

func TestCreateAndListMyProjects(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")

	createResp := doRequest(t, http.MethodPost, server.URL+"/projects", token, map[string]any{
		"name":        "Website Redesign",
		"description": "Q2 project",
	})
	require.Equal(t, http.StatusCreated, createResp.StatusCode)
	var created gen.Project
	require.NoError(t, json.NewDecoder(createResp.Body).Decode(&created))
	createResp.Body.Close()
	assert.Equal(t, "Website Redesign", created.Name)

	listResp := doRequest(t, http.MethodGet, server.URL+"/projects", token, nil)
	require.Equal(t, http.StatusOK, listResp.StatusCode)
	var paged projects.PaginatedProjectsResponse
	require.NoError(t, json.NewDecoder(listResp.Body).Decode(&paged))
	listResp.Body.Close()

	assert.Equal(t, int64(1), paged.Pagination.Total)
	require.Len(t, paged.Projects, 1)
	assert.Equal(t, "Website Redesign", paged.Projects[0].Name)
}

func TestGetProjectWithTasks(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")

	createResp := doRequest(t, http.MethodPost, server.URL+"/projects", token, map[string]string{
		"name": "P1",
	})
	var created gen.Project
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	getResp := doRequest(t, http.MethodGet, server.URL+"/projects/"+created.ID.String(), token, nil)
	require.Equal(t, http.StatusOK, getResp.StatusCode)

	var got projects.ProjectWithTasksResponse
	require.NoError(t, json.NewDecoder(getResp.Body).Decode(&got))
	getResp.Body.Close()

	assert.Equal(t, created.ID, got.Project.ID)
	assert.NotNil(t, got.Tasks) // empty slice, not nil, per sqlc emit_empty_slices
	assert.Len(t, got.Tasks, 0)
}

func TestUpdateProjectOwnerOnly(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	_, bobToken := registerUser(t, server.URL, "Bob", "bob@example.com")

	// Alice creates
	createResp := doRequest(t, http.MethodPost, server.URL+"/projects", aliceToken, map[string]string{"name": "Alice's project"})
	var created gen.Project
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	// Alice can update
	updateResp := doRequest(t, http.MethodPatch, server.URL+"/projects/"+created.ID.String(), aliceToken, map[string]string{"name": "Updated by Alice"})
	assert.Equal(t, http.StatusOK, updateResp.StatusCode)
	updateResp.Body.Close()

	// Bob cannot update
	bobUpdateResp := doRequest(t, http.MethodPatch, server.URL+"/projects/"+created.ID.String(), bobToken, map[string]string{"name": "Bob hijack"})
	assert.Equal(t, http.StatusForbidden, bobUpdateResp.StatusCode)
	bobUpdateResp.Body.Close()
}

func TestDeleteProjectOwnerOnlyCascades(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	_, bobToken := registerUser(t, server.URL, "Bob", "bob@example.com")

	createResp := doRequest(t, http.MethodPost, server.URL+"/projects", aliceToken, map[string]string{"name": "Alice's project"})
	var created gen.Project
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	// Bob cannot delete
	bobDelResp := doRequest(t, http.MethodDelete, server.URL+"/projects/"+created.ID.String(), bobToken, nil)
	assert.Equal(t, http.StatusForbidden, bobDelResp.StatusCode)
	bobDelResp.Body.Close()

	// Alice can delete
	aliceDelResp := doRequest(t, http.MethodDelete, server.URL+"/projects/"+created.ID.String(), aliceToken, nil)
	assert.Equal(t, http.StatusNoContent, aliceDelResp.StatusCode)
	aliceDelResp.Body.Close()

	// Getting the deleted project returns 404
	getResp := doRequest(t, http.MethodGet, server.URL+"/projects/"+created.ID.String(), aliceToken, nil)
	assert.Equal(t, http.StatusNotFound, getResp.StatusCode)
	getResp.Body.Close()
}

func TestListProjectsPagination(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")

	// Create 25 projects
	for i := 1; i <= 25; i++ {
		createResp := doRequest(t, http.MethodPost, server.URL+"/projects", token, map[string]string{
			"name": fmt.Sprintf("Project %d", i),
		})
		require.Equal(t, http.StatusCreated, createResp.StatusCode)
		createResp.Body.Close()
	}

	// Page 1, limit 10 → 10 results, total = 25
	resp1 := doRequest(t, http.MethodGet, server.URL+"/projects?page=1&limit=10", token, nil)
	require.Equal(t, http.StatusOK, resp1.StatusCode)
	var page1 projects.PaginatedProjectsResponse
	json.NewDecoder(resp1.Body).Decode(&page1)
	resp1.Body.Close()
	assert.Len(t, page1.Projects, 10)
	assert.Equal(t, int64(25), page1.Pagination.Total)

	// Page 3, limit 10 → 5 results
	resp3 := doRequest(t, http.MethodGet, server.URL+"/projects?page=3&limit=10", token, nil)
	var page3 projects.PaginatedProjectsResponse
	json.NewDecoder(resp3.Body).Decode(&page3)
	resp3.Body.Close()
	assert.Len(t, page3.Projects, 5)
}

func TestProjectStatsEndpoint(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")

	createResp := doRequest(t, http.MethodPost, server.URL+"/projects", token, map[string]string{"name": "P"})
	var created gen.Project
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	// Empty stats should still return a response with zero counts.
	statsResp := doRequest(t, http.MethodGet, server.URL+"/projects/"+created.ID.String()+"/stats", token, nil)
	require.Equal(t, http.StatusOK, statsResp.StatusCode)
	var stats projects.StatsResult
	json.NewDecoder(statsResp.Body).Decode(&stats)
	statsResp.Body.Close()

	assert.Equal(t, int64(0), stats.ByStatus["todo"])
	assert.Equal(t, int64(0), stats.ByStatus["in_progress"])
	assert.Equal(t, int64(0), stats.ByStatus["done"])
}

func TestProjectNotFoundReturns404(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")

	// Random UUID that doesn't exist
	resp := doRequest(t, http.MethodGet, server.URL+"/projects/00000000-0000-0000-0000-000000000000", token, nil)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	resp.Body.Close()
}

func TestProjectUnauthorizedUserCannotSee(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	_, charlieToken := registerUser(t, server.URL, "Charlie", "charlie@example.com")

	// Alice creates a project
	createResp := doRequest(t, http.MethodPost, server.URL+"/projects", aliceToken, map[string]string{"name": "Secret"})
	var created gen.Project
	json.NewDecoder(createResp.Body).Decode(&created)
	createResp.Body.Close()

	// Charlie has no visibility (not owner, no tasks assigned)
	resp := doRequest(t, http.MethodGet, server.URL+"/projects/"+created.ID.String(), charlieToken, nil)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	resp.Body.Close()

	// Charlie also can't see it in his list
	listResp := doRequest(t, http.MethodGet, server.URL+"/projects", charlieToken, nil)
	var paged projects.PaginatedProjectsResponse
	json.NewDecoder(listResp.Body).Decode(&paged)
	listResp.Body.Close()
	assert.Equal(t, int64(0), paged.Pagination.Total)
}
