package auth_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/anoniket/taskflow/backend/internal/auth"
	"github.com/anoniket/taskflow/backend/internal/config"
	"github.com/anoniket/taskflow/backend/internal/testutil"
)

// newAuthServer wires auth handlers into a minimal chi router and returns a
// running httptest server. Each test truncates the DB before running so tests
// are isolated but share the same DB connection for speed.
func newAuthServer(t *testing.T, pool *pgxpool.Pool) (*httptest.Server, *config.Config) {
	t.Helper()
	cfg := testutil.TestConfig(t)
	svc := auth.NewService(cfg, pool)
	h := auth.NewHandler(svc)

	r := chi.NewRouter()
	r.Post("/auth/register", h.Register)
	r.Post("/auth/login", h.Login)

	// Protected test endpoint to exercise the Authenticator middleware.
	r.Group(func(r chi.Router) {
		r.Use(auth.Authenticator(cfg))
		r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
			userID, email, ok := auth.UserFromContext(r.Context())
			if !ok {
				http.Error(w, "no user in context", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{
				"user_id": userID.String(),
				"email":   email,
			})
		})
	})

	return httptest.NewServer(r), cfg
}

// ---- helpers ----

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	buf, err := json.Marshal(body)
	require.NoError(t, err)
	resp, err := http.Post(url, "application/json", bytes.NewReader(buf))
	require.NoError(t, err)
	return resp
}

func getWithToken(t *testing.T, url, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, url, nil)
	require.NoError(t, err)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func decodeJSON(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	defer resp.Body.Close()
	require.NoError(t, json.NewDecoder(resp.Body).Decode(dst))
}

// ---- tests ----

func TestRegisterHappyPath(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	resp := postJSON(t, server.URL+"/auth/register", map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "password123",
	})
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	var body auth.AuthResponse
	decodeJSON(t, resp, &body)
	assert.NotEmpty(t, body.Token)
	assert.Equal(t, "Alice", body.User.Name)
	assert.Equal(t, "alice@example.com", body.User.Email)
	assert.NotEmpty(t, body.User.ID)
}

func TestRegisterDuplicateEmail(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	payload := map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "password123",
	}
	resp1 := postJSON(t, server.URL+"/auth/register", payload)
	require.Equal(t, http.StatusCreated, resp1.StatusCode)
	resp1.Body.Close()

	resp2 := postJSON(t, server.URL+"/auth/register", payload)
	require.Equal(t, http.StatusBadRequest, resp2.StatusCode)

	var body map[string]any
	decodeJSON(t, resp2, &body)
	assert.Equal(t, "validation failed", body["error"])
	fields := body["fields"].(map[string]any)
	assert.Equal(t, "already registered", fields["email"])
}

func TestRegisterEmailNormalization(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	// Register with mixed-case email
	resp1 := postJSON(t, server.URL+"/auth/register", map[string]string{
		"name":     "Alice",
		"email":    "Alice@Example.COM",
		"password": "password123",
	})
	require.Equal(t, http.StatusCreated, resp1.StatusCode)
	resp1.Body.Close()

	// Attempt to register with differently-cased version of same email
	resp2 := postJSON(t, server.URL+"/auth/register", map[string]string{
		"name":     "Bob",
		"email":    "ALICE@example.com",
		"password": "differentpass",
	})
	require.Equal(t, http.StatusBadRequest, resp2.StatusCode, "should detect duplicate regardless of case")
}

func TestRegisterValidation(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	cases := []struct {
		name     string
		body     map[string]string
		expField string
	}{
		{"missing name", map[string]string{"email": "a@b.com", "password": "password123"}, "name"},
		{"missing email", map[string]string{"name": "A", "password": "password123"}, "email"},
		{"invalid email", map[string]string{"name": "A", "email": "not-an-email", "password": "password123"}, "email"},
		{"short password", map[string]string{"name": "A", "email": "a@b.com", "password": "short"}, "password"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := postJSON(t, server.URL+"/auth/register", tc.body)
			require.Equal(t, http.StatusBadRequest, resp.StatusCode)

			var body map[string]any
			decodeJSON(t, resp, &body)
			assert.Equal(t, "validation failed", body["error"])
			fields := body["fields"].(map[string]any)
			assert.Contains(t, fields, tc.expField)
		})
	}
}

func TestLoginHappyPath(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	// Register first
	regResp := postJSON(t, server.URL+"/auth/register", map[string]string{
		"name":     "Alice",
		"email":    "alice@example.com",
		"password": "password123",
	})
	require.Equal(t, http.StatusCreated, regResp.StatusCode)
	regResp.Body.Close()

	// Then log in
	loginResp := postJSON(t, server.URL+"/auth/login", map[string]string{
		"email":    "alice@example.com",
		"password": "password123",
	})
	require.Equal(t, http.StatusOK, loginResp.StatusCode)

	var body auth.AuthResponse
	decodeJSON(t, loginResp, &body)
	assert.NotEmpty(t, body.Token)
	assert.Equal(t, "alice@example.com", body.User.Email)
}

func TestLoginWrongPassword(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	regResp := postJSON(t, server.URL+"/auth/register", map[string]string{
		"name": "Alice", "email": "alice@example.com", "password": "password123",
	})
	regResp.Body.Close()

	loginResp := postJSON(t, server.URL+"/auth/login", map[string]string{
		"email": "alice@example.com", "password": "wrongpassword",
	})
	require.Equal(t, http.StatusUnauthorized, loginResp.StatusCode)

	var body map[string]string
	decodeJSON(t, loginResp, &body)
	assert.Equal(t, "invalid credentials", body["error"])
}

func TestLoginNonexistentUser(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	loginResp := postJSON(t, server.URL+"/auth/login", map[string]string{
		"email": "nobody@example.com", "password": "password123",
	})
	// 401, not 404 — avoid email enumeration.
	require.Equal(t, http.StatusUnauthorized, loginResp.StatusCode)

	var body map[string]string
	decodeJSON(t, loginResp, &body)
	assert.Equal(t, "invalid credentials", body["error"])
}

func TestAuthMiddlewareMissingToken(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	resp := getWithToken(t, server.URL+"/me", "")
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddlewareMalformedToken(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	cases := []string{
		"not-a-jwt",
		"Bearer",
		"Basic sometoken",
		"Bearer eyNOT.A.VALID.JWT",
	}
	for _, tc := range cases {
		t.Run(tc, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodGet, server.URL+"/me", nil)
			require.NoError(t, err)
			if !strings.HasPrefix(tc, "not-a-jwt") {
				req.Header.Set("Authorization", tc)
			} else {
				req.Header.Set("Authorization", tc)
			}
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
			resp.Body.Close()
		})
	}
}

func TestAuthMiddlewareExpiredToken(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, cfg := newAuthServer(t, pool)
	defer server.Close()

	// Hand-craft an expired JWT
	expired := jwt.NewWithClaims(jwt.SigningMethodHS256, auth.Claims{
		UserID: uuid.New(),
		Email:  "expired@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-48 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-24 * time.Hour)),
		},
	})
	signed, err := expired.SignedString([]byte(cfg.JWTSecret))
	require.NoError(t, err)

	resp := getWithToken(t, server.URL+"/me", signed)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthMiddlewareValidTokenReachesHandler(t *testing.T) {
	pool := testutil.SetupTestDB(t)
	defer pool.Close()
	testutil.TruncateAll(t, pool)

	server, _ := newAuthServer(t, pool)
	defer server.Close()

	// Register to get a valid token
	regResp := postJSON(t, server.URL+"/auth/register", map[string]string{
		"name": "Alice", "email": "alice@example.com", "password": "password123",
	})
	var authBody auth.AuthResponse
	decodeJSON(t, regResp, &authBody)

	resp := getWithToken(t, server.URL+"/me", authBody.Token)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var meBody map[string]string
	decodeJSON(t, resp, &meBody)
	assert.Equal(t, "alice@example.com", meBody["email"])
	assert.Equal(t, authBody.User.ID, meBody["user_id"])
}
