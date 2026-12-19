package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func TestQRPassIssuancePostgres(t *testing.T) {
	ctx := t.Context()
	db := testDatabase(t)
	store := NewPostgresStore(db)
	service, err := NewService(store)
	if err != nil {
		t.Fatal(err)
	}
	var seed [32]byte
	rand.Read(seed[:])
	signer, err := qrpass.NewSigner(base64.StdEncoding.EncodeToString(seed[:]))
	if err != nil {
		t.Fatal(err)
	}
	api := http.NewServeMux()
	Register(api, service, true, signer)

	password := rand.Text()
	createAccount := func(email, role string) (int64, *http.Cookie) {
		t.Helper()
		if err := service.createUser(ctx, email, role, password, role); err != nil {
			t.Fatal(err)
		}
		var id int64
		if err := db.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", email).Scan(&id); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"email":%q,"password":%q}`, email, password)
		response := checkAPI(t, api, "POST /api/auth/login", body, nil, http.StatusOK)
		return id, response.Result().Cookies()[0]
	}

	guestID, guest := createAccount("pass-guest@example.test", "guest")
	employeeID, employee := createAccount("pass-employee@example.test", "employee")
	_, admin := createAccount("pass-admin@example.test", "admin")
	visitorID, _ := createAccount("pass-visitor@example.test", "guest")

	var roomID int64
	err = db.QueryRow(ctx, `
		INSERT INTO rooms (name, capacity, employee_reserved_seats)
		VALUES ('QR test room', 2, 1) RETURNING id
	`).Scan(&roomID)
	if err != nil {
		t.Fatal(err)
	}
	route := fmt.Sprintf("POST /api/rooms/%d/passes", roomID)
	execute := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	issue := func(cookie *http.Cookie, ownerID int64) qrpass.Claims {
		t.Helper()
		response := checkAPI(t, api, route, "", cookie, http.StatusCreated)
		var pass issuedQRPass
		if err := json.Unmarshal(response.Body.Bytes(), &pass); err != nil {
			t.Fatal(err)
		}
		claims, err := qrpass.Verify(signer.PublicKey(), pass.Token, roomID, time.Now())
		if err != nil {
			t.Fatalf("issued token verification: %v", err)
		}
		if pass.RoomID != roomID || !pass.ExpiresAt.Equal(claims.ExpiresAt()) {
			t.Fatalf("unexpected API response: %+v", pass)
		}
		stored, err := store.getQRPass(ctx, claims.ID)
		if err != nil || stored.UserID != ownerID || stored.RoomID != roomID ||
			stored.RevokedAt != nil || stored.UsedAt != nil || !stored.ExpiresAt.Equal(pass.ExpiresAt) {
			t.Fatalf("unexpected stored pass: %+v, %v", stored, err)
		}
		return claims
	}

	checkAPI(t, api, route, "", nil, http.StatusUnauthorized)
	checkAPI(t, api, "POST /api/rooms/0/passes", "", guest, http.StatusBadRequest)
	checkAPI(t, api, "POST /api/rooms/999999/passes", "", guest, http.StatusNotFound)
	checkAPI(t, api, route, "", guest, http.StatusForbidden)
	execute("INSERT INTO user_room_access (user_id, room_id) VALUES ($1, $2)", guestID, roomID)
	execute("INSERT INTO room_access_rules (room_id, role) VALUES ($1, 'employee')", roomID)

	first := issue(guest, guestID)
	second := issue(guest, guestID)
	previous, err := store.getQRPass(ctx, first.ID)
	if err != nil || previous.RevokedAt == nil || first.ID == second.ID {
		t.Fatalf("previous pass was not revoked: %+v, %v", previous, err)
	}
	var visits int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM room_visits").Scan(&visits); err != nil || visits != 0 {
		t.Fatalf("issuing a pass affected occupancy: %d, %v", visits, err)
	}

	execute("INSERT INTO room_visits (user_id, room_id, role_at_entry) VALUES ($1, $2, 'guest')", visitorID, roomID)
	checkAPI(t, api, route, "", guest, http.StatusConflict)
	active, err := store.getQRPass(ctx, second.ID)
	if err != nil || active.RevokedAt != nil {
		t.Fatalf("failed issuance revoked previous pass: %+v, %v", active, err)
	}
	issue(employee, employeeID)
	execute("INSERT INTO room_visits (user_id, room_id, role_at_entry) VALUES ($1, $2, 'employee')", employeeID, roomID)
	checkAPI(t, api, route, "", admin, http.StatusConflict)
	checkAPI(t, api, route, "", employee, http.StatusConflict)

	execute("UPDATE rooms SET active = false WHERE id = $1", roomID)
	checkAPI(t, api, route, "", guest, http.StatusNotFound)
	execute("UPDATE users SET active = false WHERE id = $1", guestID)
	checkAPI(t, api, route, "", guest, http.StatusUnauthorized)
}
