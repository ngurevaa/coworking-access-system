package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := pgx.Identifier{"auth_test_" + rand.Text()}.Sanitize()
	config.ConnConfig.RuntimeParams["search_path"] = name
	db, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if _, err := db.Exec(t.Context(), "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(context.Background(), "DROP SCHEMA "+name+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if err := Migrate(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestAuthenticationPostgres(t *testing.T) {
	ctx := t.Context()
	db := testDatabase(t)
	service, err := NewService(NewPostgresStore(db))
	if err != nil {
		t.Fatal(err)
	}
	api := http.NewServeMux()
	Register(api, service, true, nil)
	password := rand.Text()
	body := fmt.Sprintf(`{"email":"guest@example.test","name":"Guest","password":%q}`, password)
	checkAPI(t, api, "POST /api/auth/register", body, nil, http.StatusCreated)
	if err := service.CreateEmployee(ctx, "employee@example.test", "Employee", password); err != nil {
		t.Fatal(err)
	}
	if err := service.CreateAdmin(ctx, "admin@example.test", "Admin", password); err != nil {
		t.Fatal(err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("reapplying schema: %v", err)
	}

	hashes := make(map[string]bool)
	for _, role := range []string{"guest", "employee", "admin"} {
		var hash string
		if err := db.QueryRow(ctx, "SELECT password_hash FROM users WHERE role = $1", role).Scan(&hash); err != nil {
			t.Fatal(err)
		}
		if hashes[hash] || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
			t.Fatalf("expected a distinct bcrypt hash for %s", role)
		}
		hashes[hash] = true
	}
	_, err = db.Exec(ctx, "UPDATE users SET password_hash = 'invalid' WHERE role = 'guest'")
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "users_password_hash_bcrypt" {
		t.Fatal("expected PostgreSQL to reject plaintext")
	}

	login := func(role string) *http.Cookie {
		t.Helper()
		body := fmt.Sprintf(`{"email":"%s@example.test","password":%q}`, role, password)
		resp := checkAPI(t, api, "POST /api/auth/login", body, nil, http.StatusOK)
		cookies := resp.Result().Cookies()
		if len(cookies) != 1 || cookies[0].Name != cookieName || !cookies[0].HttpOnly || !cookies[0].Secure {
			t.Fatal("expected a secure session cookie")
		}
		if strings.Contains(resp.Body.String(), password) || strings.Contains(resp.Body.String(), "$2") {
			t.Fatal("login exposed credentials")
		}
		return cookies[0]
	}
	bad := fmt.Sprintf(`{"email":"guest@example.test","password":%q}`, rand.Text())
	checkAPI(t, api, "POST /api/auth/login", bad, nil, http.StatusUnauthorized)
	guest, employee, admin := login("guest"), login("employee"), login("admin")
	checkAPI(t, api, "GET /api/rooms", "", guest, http.StatusOK)
	checkAPI(t, api, "POST /api/employee-request", "", employee, http.StatusForbidden)
	checkAPI(t, api, "POST /api/employee-request", "", guest, http.StatusCreated)
	checkAPI(t, api, "GET /api/employee-request", "", guest, http.StatusOK)
	for _, route := range []string{"GET /api/admin/users", "GET /api/admin/employee-requests", "PATCH /api/admin/employee-requests/1"} {
		checkAPI(t, api, route, "{", guest, http.StatusForbidden)
		checkAPI(t, api, route, "{", employee, http.StatusForbidden)
	}
	users := checkAPI(t, api, "GET /api/admin/users", "", admin, http.StatusOK)
	if strings.Contains(users.Body.String(), password) || strings.Contains(users.Body.String(), "$2") {
		t.Fatal("user list exposed credentials")
	}
	checkAPI(t, api, "GET /api/admin/employee-requests", "", admin, http.StatusOK)
	checkAPI(t, api, "PATCH /api/admin/employee-requests/1", `{"status":"approved"}`, admin, http.StatusOK)
	checkAPI(t, api, "POST /api/employee-request", "", guest, http.StatusForbidden)

	checkAPI(t, api, "POST /api/auth/logout", "", guest, http.StatusNoContent)
	checkAPI(t, api, "GET /api/auth/me", "", guest, http.StatusUnauthorized)
	checkAPI(t, api, "POST /api/auth/logout", "", guest, http.StatusUnauthorized)
	if _, err := db.Exec(ctx, "UPDATE users SET active = false WHERE role = 'admin'"); err != nil {
		t.Fatal(err)
	}
	checkAPI(t, api, "GET /api/admin/users", "", admin, http.StatusUnauthorized)
	checkAPI(t, api, "GET /api/auth/me", "", employee, http.StatusOK)
	if _, err := db.Exec(ctx, "UPDATE sessions SET expires_at = now()"); err != nil {
		t.Fatal(err)
	}
	checkAPI(t, api, "GET /api/auth/me", "", employee, http.StatusUnauthorized)
}
