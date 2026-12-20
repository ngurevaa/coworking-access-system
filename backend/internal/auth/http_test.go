package auth

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordHash(t *testing.T) {
	password := rand.Text()
	first, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	second, err := hashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) == password || string(first) == string(second) {
		t.Fatal("expected individually salted password hashes")
	}
	if cost, err := bcrypt.Cost(first); err != nil || cost < bcrypt.DefaultCost {
		t.Fatal("expected a bcrypt hash with at least the default cost")
	}
	if !first.matches(password) || first.matches(password+"x") || passwordHash(password).matches(password) {
		t.Fatal("password verification must only accept a matching hash")
	}
}

func checkAPI(t *testing.T, api http.Handler, route, body string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
	t.Helper()
	method, path, _ := strings.Cut(route, " ")
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	api.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("%s returned %d, want %d", route, rec.Code, want)
	}
	return rec
}

func TestPrivateRoutesRejectMissingOrMalformedSession(t *testing.T) {
	api := http.NewServeMux()
	Register(api, &Service{}, true, nil)
	for _, route := range []string{
		"GET /api/auth/me",
		"POST /api/auth/logout",
		"GET /api/rooms",
		"POST /api/rooms/1/passes",
		"DELETE /api/rooms/1/passes/00000000000000000000000000000000",
		"GET /api/employee-request",
		"POST /api/employee-request",
		"GET /api/admin/users",
		"GET /api/admin/employee-requests",
		"PATCH /api/admin/employee-requests/1",
	} {
		t.Run(route, func(t *testing.T) {
			// Even a malformed PATCH body must not be processed before authentication.
			for _, cookie := range []*http.Cookie{
				nil,
				{Name: cookieName, Value: "invalid"},
				{Name: cookieName, Value: strings.Repeat("!", 43)},
			} {
				checkAPI(t, api, route, "{", cookie, http.StatusUnauthorized)
			}
		})
	}
}

func TestPublicAuthRoutes(t *testing.T) {
	api := http.NewServeMux()
	Register(api, &Service{}, true, nil)
	checkAPI(t, api, "POST /api/auth/login", "{}", nil, http.StatusUnauthorized)
	checkAPI(t, api, "POST /api/auth/register", "{}", nil, http.StatusBadRequest)
	for _, path := range []string{"/api/auth/login", "/api/auth/register", "/api/auth/logout", "/api/rooms/1/passes"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rec := httptest.NewRecorder()
		api.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("cross-site POST %s returned %d", path, rec.Code)
		}
	}
}
