package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	dbgen "github.com/luponetn/onrun/internal/db/generated"
	"github.com/luponetn/onrun/internal/jwt"
)

const (
	testAccessSecret  = "test-access-secret-key-32-chars!"
	testRefreshSecret = "test-refresh-secret-key-32-chars"
)

type mockQuerier struct {
	dbgen.Querier
	usersByEmail map[string]dbgen.User
	usersByID    map[string]dbgen.User
	nextSeq      byte
}

func newMockQuerier() *mockQuerier {
	return &mockQuerier{
		usersByEmail: make(map[string]dbgen.User),
		usersByID:    make(map[string]dbgen.User),
	}
}

func (m *mockQuerier) CreateUser(_ context.Context, arg dbgen.CreateUserParams) (dbgen.User, error) {
	if _, exists := m.usersByEmail[arg.Email]; exists {
		return dbgen.User{}, &pgconn.PgError{Code: "23505"}
	}

	m.nextSeq++
	var raw [16]byte
	raw[0] = 0x10
	raw[15] = m.nextSeq
	id := pgtype.UUID{Bytes: raw, Valid: true}

	now := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	user := dbgen.User{
		ID:           id,
		Fullname:     arg.Fullname,
		Email:        arg.Email,
		PasswordHash: arg.PasswordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	m.usersByEmail[arg.Email] = user
	m.usersByID[formatUUID(id)] = user
	return user, nil
}

func (m *mockQuerier) GetUserByEmail(_ context.Context, email string) (dbgen.User, error) {
	u, ok := m.usersByEmail[email]
	if !ok {
		return dbgen.User{}, pgx.ErrNoRows
	}
	return u, nil
}

func (m *mockQuerier) GetUserByID(_ context.Context, id pgtype.UUID) (dbgen.GetUserByIDRow, error) {
	u, ok := m.usersByID[formatUUID(id)]
	if !ok {
		return dbgen.GetUserByIDRow{}, pgx.ErrNoRows
	}
	return dbgen.GetUserByIDRow{
		ID:        u.ID,
		Fullname:  u.Fullname,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}, nil
}

func setupTestRouter() (*gin.Engine, *mockQuerier) {
	gin.SetMode(gin.TestMode)
	q := newMockQuerier()
	jwtMgr := jwt.New(testAccessSecret, testRefreshSecret)
	svc := NewService(q, jwtMgr)
	handler := NewHandler(svc)

	router := gin.New()
	v1 := router.Group("/api/v1")
	NewRouter(handler, jwtMgr, v1).SetupRoutes()
	return router, q
}

func doJSON(router *gin.Engine, method, path string, body any, bearer string) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reader = bytes.NewReader(b)
	} else {
		reader = bytes.NewReader(nil)
	}

	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAuthEndToEndFlow(t *testing.T) {
	router, q := setupTestRouter()

	// 1. Register user (mixed-case email should be normalized)
	regRec := doJSON(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullname": "  Jane Doe  ",
		"email":    "Jane.Doe@Example.COM",
		"password": "supersecretpassword",
	}, "")
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d; body=%s", regRec.Code, http.StatusCreated, regRec.Body.String())
	}

	// Ensure password_hash is never leaked in JSON
	if strings.Contains(regRec.Body.String(), "password_hash") {
		t.Fatalf("response unexpectedly contained password_hash")
	}

	var regResp AuthResponse
	if err := json.Unmarshal(regRec.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if regResp.User.Email != "jane.doe@example.com" {
		t.Errorf("email = %q, want %q", regResp.User.Email, "jane.doe@example.com")
	}
	if regResp.User.Fullname != "Jane Doe" {
		t.Errorf("fullname = %q, want %q", regResp.User.Fullname, "Jane Doe")
	}
	if regResp.AccessToken == "" || regResp.RefreshToken == "" {
		t.Fatal("expected non-empty access and refresh tokens")
	}

	stored := q.usersByEmail["jane.doe@example.com"]
	if stored.PasswordHash == "supersecretpassword" || stored.PasswordHash == "" {
		t.Fatal("expected stored password to be bcrypt-hashed")
	}

	// 2. Duplicate registration returns 409 Conflict
	dupRec := doJSON(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
		"fullname": "Jane Doe",
		"email":    "jane.doe@example.com",
		"password": "supersecretpassword",
	}, "")
	if dupRec.Code != http.StatusConflict {
		t.Fatalf("duplicate register status = %d, want %d", dupRec.Code, http.StatusConflict)
	}

	// 3. Login with valid credentials
	loginRec := doJSON(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "JANE.DOE@example.com",
		"password": "supersecretpassword",
	}, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d; body=%s", loginRec.Code, http.StatusOK, loginRec.Body.String())
	}
	var loginResp AuthResponse
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	// 4. Access protected /me endpoint
	meRec := doJSON(router, http.MethodGet, "/api/v1/auth/me", nil, loginResp.AccessToken)
	if meRec.Code != http.StatusOK {
		t.Fatalf("/me status = %d, want %d; body=%s", meRec.Code, http.StatusOK, meRec.Body.String())
	}
	var meResp UserResponse
	if err := json.Unmarshal(meRec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("decode /me response: %v", err)
	}
	if meResp.ID != regResp.User.ID || meResp.Email != "jane.doe@example.com" {
		t.Errorf("unexpected /me user: %+v", meResp)
	}

	// 5. Refresh token issues a new token pair
	refreshRec := doJSON(router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": loginResp.RefreshToken,
	}, "")
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d, want %d; body=%s", refreshRec.Code, http.StatusOK, refreshRec.Body.String())
	}

	// 6. Access token cannot be used on /refresh and refresh token cannot be used on /me
	badRefresh := doJSON(router, http.MethodPost, "/api/v1/auth/refresh", map[string]string{
		"refresh_token": loginResp.AccessToken,
	}, "")
	if badRefresh.Code != http.StatusUnauthorized {
		t.Fatalf("access token on /refresh status = %d, want %d", badRefresh.Code, http.StatusUnauthorized)
	}
	badMe := doJSON(router, http.MethodGet, "/api/v1/auth/me", nil, loginResp.RefreshToken)
	if badMe.Code != http.StatusUnauthorized {
		t.Fatalf("refresh token on /me status = %d, want %d", badMe.Code, http.StatusUnauthorized)
	}
}

func TestAuthValidationAndFailures(t *testing.T) {
	router, _ := setupTestRouter()

	t.Run("validation errors on register", func(t *testing.T) {
		rec := doJSON(router, http.MethodPost, "/api/v1/auth/register", map[string]string{
			"fullname": "A",
			"email":    "not-an-email",
			"password": "short",
		}, "")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
		var errResp map[string]string
		if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
			t.Fatalf("decode error response: %v", err)
		}
		if errResp["error"] == "" {
			t.Fatalf("expected non-empty error field, got: %+v", errResp)
		}
	})

	t.Run("malformed JSON returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader("{bad"))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("unknown user login returns 401", func(t *testing.T) {
		rec := doJSON(router, http.MethodPost, "/api/v1/auth/login", map[string]string{
			"email":    "nobody@example.com",
			"password": "password123",
		}, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("missing bearer header on /me returns 401", func(t *testing.T) {
		rec := doJSON(router, http.MethodGet, "/api/v1/auth/me", nil, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}
