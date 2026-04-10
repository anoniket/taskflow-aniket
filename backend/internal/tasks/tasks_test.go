package tasks_test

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
	"github.com/anoniket/taskflow/backend/internal/tasks"
	"github.com/anoniket/taskflow/backend/internal/testutil"
)

func fullServer(t *testing.T, pool *pgxpool.Pool) *httptest.Server {
	t.Helper()
	cfg := testutil.TestConfig(t)

	authSvc := auth.NewService(cfg, pool)
	authH := auth.NewHandler(authSvc)

	projSvc := projects.NewService(pool)
	projH := projects.NewHandler(projSvc)

	taskSvc := tasks.NewService(pool)
	taskH := tasks.NewHandler(taskSvc)

	r := chi.NewRouter()
	r.Post("/auth/register", authH.Register)
	r.Post("/auth/login", authH.Login)

	r.Group(func(r chi.Router) {
		r.Use(auth.Authenticator(cfg))
		r.Post("/projects", projH.Create)
		r.Get("/projects/{id}", projH.Get)
		r.Get("/projects/{id}/tasks", taskH.List)
		r.Post("/projects/{id}/tasks", taskH.Create)
		r.Patch("/tasks/{id}", taskH.Update)
		r.Delete("/tasks/{id}", taskH.Delete)
	})

	return httptest.NewServer(r)
}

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

func createProject(t *testing.T, serverURL, token, name string) gen.Project {
	t.Helper()
	resp := doRequest(t, http.MethodPost, serverURL+"/projects", token, map[string]string{"name": name})
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var p gen.Project
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&p))
	return p
}

func createTask(t *testing.T, serverURL, token string, projectID string, body map[string]any) gen.Task {
	t.Helper()
	resp := doRequest(t, http.MethodPost, serverURL+"/projects/"+projectID+"/tasks", token, body)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var task gen.Task
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&task))
	return task
}

func doRequest(t *testing.T, method, url, token string, body any) *http.Response {
	t.Helper()
	var rdr *bytes.Reader
	if body != nil {
		buf, _ := json.Marshal(body)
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

func TestCreateAndUpdateTask(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")
	project := createProject(t, server.URL, token, "Project One")

	task := createTask(t, server.URL, token, project.ID.String(), map[string]any{
		"title":    "Write tests",
		"priority": "high",
	})
	assert.Equal(t, "Write tests", task.Title)
	assert.Equal(t, gen.TaskStatusTodo, task.Status)
	assert.Equal(t, gen.TaskPriorityHigh, task.Priority)

	// PATCH the status to done
	updateResp := doRequest(t, http.MethodPatch, server.URL+"/tasks/"+task.ID.String(), token, map[string]any{
		"status": "done",
	})
	defer updateResp.Body.Close()
	require.Equal(t, http.StatusOK, updateResp.StatusCode)
	var updated gen.Task
	require.NoError(t, json.NewDecoder(updateResp.Body).Decode(&updated))
	assert.Equal(t, gen.TaskStatusDone, updated.Status)
}

func TestFilterTasksByStatus(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")
	project := createProject(t, server.URL, token, "P")

	createTask(t, server.URL, token, project.ID.String(), map[string]any{"title": "T1", "status": "todo"})
	createTask(t, server.URL, token, project.ID.String(), map[string]any{"title": "T2", "status": "in_progress"})
	createTask(t, server.URL, token, project.ID.String(), map[string]any{"title": "T3", "status": "done"})

	resp := doRequest(t, http.MethodGet, server.URL+"/projects/"+project.ID.String()+"/tasks?status=todo", token, nil)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var paged tasks.PaginatedTasksResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&paged))
	require.Len(t, paged.Tasks, 1)
	assert.Equal(t, gen.TaskStatusTodo, paged.Tasks[0].Status)
}

func TestFilterTasksByAssignee(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	alice, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	bob, _ := registerUser(t, server.URL, "Bob", "bob@example.com")
	project := createProject(t, server.URL, aliceToken, "P")

	// Create tasks assigned to different users
	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "For Alice", "assignee_id": alice.ID})
	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "For Bob", "assignee_id": bob.ID})
	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "Unassigned"})

	resp := doRequest(t, http.MethodGet,
		server.URL+"/projects/"+project.ID.String()+"/tasks?assignee="+bob.ID, aliceToken, nil)
	defer resp.Body.Close()

	var paged tasks.PaginatedTasksResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&paged))
	require.Len(t, paged.Tasks, 1)
	assert.Equal(t, "For Bob", paged.Tasks[0].Title)
}

func TestFilterTasksCombined(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	alice, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	project := createProject(t, server.URL, aliceToken, "P")

	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "match", "status": "done", "assignee_id": alice.ID})
	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "wrong status", "status": "todo", "assignee_id": alice.ID})
	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "wrong assignee", "status": "done"})

	resp := doRequest(t, http.MethodGet,
		server.URL+"/projects/"+project.ID.String()+"/tasks?status=done&assignee="+alice.ID, aliceToken, nil)
	defer resp.Body.Close()

	var paged tasks.PaginatedTasksResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&paged))
	require.Len(t, paged.Tasks, 1)
	assert.Equal(t, "match", paged.Tasks[0].Title)
}

func TestListTasksPagination(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, token := registerUser(t, server.URL, "Alice", "alice@example.com")
	project := createProject(t, server.URL, token, "P")

	for i := 1; i <= 60; i++ {
		createTask(t, server.URL, token, project.ID.String(), map[string]any{"title": fmt.Sprintf("Task %d", i)})
	}

	resp := doRequest(t, http.MethodGet,
		server.URL+"/projects/"+project.ID.String()+"/tasks?page=1&limit=25", token, nil)
	defer resp.Body.Close()
	var paged tasks.PaginatedTasksResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&paged))
	assert.Len(t, paged.Tasks, 25)
	assert.Equal(t, int64(60), paged.Pagination.Total)
}

func TestDeleteTaskByCreator(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	// Alice owns the project, Bob gets assigned a task so he can see the project.
	// Bob then creates a task (he's creator), and Bob can delete his own task.
	alice, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	bob, bobToken := registerUser(t, server.URL, "Bob", "bob@example.com")
	_ = alice

	project := createProject(t, server.URL, aliceToken, "P")

	// Alice assigns a task to Bob so Bob has project visibility.
	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "visibility token", "assignee_id": bob.ID})

	// Bob creates a task (he's the creator now, and he has visibility).
	bobTask := createTask(t, server.URL, bobToken, project.ID.String(), map[string]any{"title": "Bob's task"})

	// Bob can delete his own task.
	resp := doRequest(t, http.MethodDelete, server.URL+"/tasks/"+bobTask.ID.String(), bobToken, nil)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestDeleteTaskByProjectOwner(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	alice, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	bob, bobToken := registerUser(t, server.URL, "Bob", "bob@example.com")
	_ = alice

	project := createProject(t, server.URL, aliceToken, "P")

	// Give Bob visibility by assigning him a throwaway task
	createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "visibility", "assignee_id": bob.ID})

	// Bob creates a task he owns
	bobTask := createTask(t, server.URL, bobToken, project.ID.String(), map[string]any{"title": "Bob's task"})

	// Alice (project owner, not task creator) can still delete Bob's task
	resp := doRequest(t, http.MethodDelete, server.URL+"/tasks/"+bobTask.ID.String(), aliceToken, nil)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)
}

func TestDeleteTaskUnauthorized(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	_, charlieToken := registerUser(t, server.URL, "Charlie", "charlie@example.com")

	project := createProject(t, server.URL, aliceToken, "P")
	task := createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "Alice's task"})

	// Charlie (not project owner, not task creator) cannot delete
	resp := doRequest(t, http.MethodDelete, server.URL+"/tasks/"+task.ID.String(), charlieToken, nil)
	defer resp.Body.Close()
	// He doesn't have project visibility either, so this returns 403 via visibility check.
	// Actually, the Delete flow checks creator first, then project owner — so it returns 403.
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestPatchTaskRequiresProjectVisibility(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server := fullServer(t, pool)
	defer server.Close()

	_, aliceToken := registerUser(t, server.URL, "Alice", "alice@example.com")
	_, charlieToken := registerUser(t, server.URL, "Charlie", "charlie@example.com")

	project := createProject(t, server.URL, aliceToken, "P")
	task := createTask(t, server.URL, aliceToken, project.ID.String(), map[string]any{"title": "Alice's task"})

	// Charlie has no visibility → 403
	resp := doRequest(t, http.MethodPatch, server.URL+"/tasks/"+task.ID.String(), charlieToken, map[string]any{"status": "done"})
	defer resp.Body.Close()
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
}
