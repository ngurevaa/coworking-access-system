package auth

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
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
	adminID, admin := createAccount("pass-admin@example.test", "admin")
	visitorID, visitor := createAccount("pass-visitor@example.test", "guest")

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
	tokens := make(map[[16]byte]string)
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
		if pass.PassID != hex.EncodeToString(claims.ID[:]) || pass.RoomID != roomID || !pass.ExpiresAt.Equal(claims.ExpiresAt()) {
			t.Fatalf("unexpected API response: %+v", pass)
		}
		stored, err := store.getQRPass(ctx, claims.ID)
		if err != nil || stored.UserID != ownerID || stored.RoomID != roomID ||
			stored.RevokedAt != nil || stored.UsedAt != nil || !stored.ExpiresAt.Equal(pass.ExpiresAt) {
			t.Fatalf("unexpected stored pass: %+v, %v", stored, err)
		}
		tokens[claims.ID] = pass.Token
		return claims
	}

	checkAPI(t, api, route, "", nil, http.StatusUnauthorized)
	checkAPI(t, api, "POST /api/rooms/0/passes", "", guest, http.StatusBadRequest)
	checkAPI(t, api, "POST /api/rooms/999999/passes", "", guest, http.StatusNotFound)
	checkAPI(t, api, route, "", guest, http.StatusForbidden)
	execute("INSERT INTO user_room_access (user_id, room_id) VALUES ($1, $2)", guestID, roomID)
	execute("INSERT INTO user_room_access (user_id, room_id) VALUES ($1, $2)", visitorID, roomID)
	execute("INSERT INTO room_access_rules (room_id, role) VALUES ($1, 'employee')", roomID)

	settings := `{"name":"Новая зона","capacity":5,"employeeReservedSeats":2}`
	checkAPI(t, api, "POST /api/admin/rooms", settings, guest, http.StatusForbidden)
	checkAPI(t, api, "POST /api/admin/rooms", settings, admin, http.StatusCreated)
	checkAPI(t, api, "POST /api/admin/rooms", settings, admin, http.StatusConflict)
	checkAPI(t, api, "POST /api/admin/rooms", `{"name":"Ошибка","capacity":2,"employeeReservedSeats":3}`, admin, http.StatusBadRequest)
	var newRoomID int64
	if err := db.QueryRow(ctx, "SELECT id FROM rooms WHERE name = 'Новая зона'").Scan(&newRoomID); err != nil {
		t.Fatal(err)
	}
	newRoomRoute := fmt.Sprintf("/api/admin/rooms/%d", newRoomID)
	checkAPI(t, api, "PATCH "+newRoomRoute, `{"name":"Рабочая зона","capacity":6,"employeeReservedSeats":3}`, admin, http.StatusNoContent)
	newPassRoute := fmt.Sprintf("/api/rooms/%d/passes", newRoomID)
	newPassResponse := checkAPI(t, api, "POST "+newPassRoute, "", guest, http.StatusCreated)
	var newPass issuedQRPass
	if err := json.Unmarshal(newPassResponse.Body.Bytes(), &newPass); err != nil {
		t.Fatal(err)
	}
	checkAPI(t, api, "DELETE "+newPassRoute+"/"+newPass.PassID, "", guest, http.StatusNoContent)

	// Both guests request the last guest seat at the same time.
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, owner := range []struct {
		id     int64
		cookie *http.Cookie
	}{{guestID, guest}, {visitorID, visitor}} {
		go func() {
			<-start
			_, err := store.issueQRPass(ctx, owner.id, roomID, sessionDigest(owner.cookie.Value), signer)
			results <- err
		}()
	}
	close(start)
	succeeded, denied := 0, 0
	for range 2 {
		switch err := <-results; {
		case err == nil:
			succeeded++
		case errors.Is(err, errGuestSeatsFull):
			denied++
		default:
			t.Fatalf("unexpected reservation result: %v", err)
		}
	}
	if succeeded != 1 || denied != 1 {
		t.Fatalf("expected one reservation and one refusal, got %d and %d", succeeded, denied)
	}
	// Simulate the lapse of the winning reservation without waiting 30 seconds.
	execute(`UPDATE qr_passes SET issued_at = issued_at - interval '31 seconds',
		expires_at = expires_at - interval '31 seconds' WHERE room_id = $1`, roomID)

	roomFor := func(id int64, role string) Room {
		t.Helper()
		rooms, err := store.listRooms(ctx, User{ID: id, Role: role})
		if err != nil {
			t.Fatal(err)
		}
		for _, room := range rooms {
			if room.ID == roomID {
				return room
			}
		}
		t.Fatal("test room not found")
		return Room{}
	}

	first := issue(guest, guestID)
	second := issue(guest, guestID)
	cancelRoute := func(claims qrpass.Claims) string {
		return fmt.Sprintf("DELETE /api/rooms/%d/passes/%s", roomID, hex.EncodeToString(claims.ID[:]))
	}
	checkAPI(t, api, cancelRoute(second), "", nil, http.StatusUnauthorized)
	checkAPI(t, api, cancelRoute(second), "", visitor, http.StatusNoContent)
	checkAPI(t, api, cancelRoute(first), "", guest, http.StatusNoContent)
	previous, err := store.getQRPass(ctx, first.ID)
	if err != nil || previous.RevokedAt == nil || first.ID == second.ID || !second.ExpiresAt().Equal(first.ExpiresAt()) {
		t.Fatalf("previous pass was not revoked: %+v, %v", previous, err)
	}
	var visits int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM room_visits").Scan(&visits); err != nil || visits != 0 {
		t.Fatalf("issuing a pass affected occupancy: %d, %v", visits, err)
	}

	ownerRoom, otherRoom := roomFor(guestID, "guest"), roomFor(visitorID, "guest")
	if ownerRoom.Occupied != 0 || ownerRoom.Held != 1 || ownerRoom.Available != 1 ||
		ownerRoom.GuestAvailable != 0 || !ownerRoom.OwnReservation || otherRoom.OwnReservation {
		t.Fatalf("incorrect availability for owner or other user: %+v, %+v", ownerRoom, otherRoom)
	}
	checkAPI(t, api, route, "", visitor, http.StatusConflict)
	execute("DELETE FROM user_room_access WHERE user_id = $1 AND room_id = $2", guestID, roomID)
	checkAPI(t, api, route, "", guest, http.StatusForbidden)
	active, err := store.getQRPass(ctx, second.ID)
	if err != nil || active.RevokedAt != nil {
		t.Fatalf("failed issuance revoked previous pass: %+v, %v", active, err)
	}
	execute("INSERT INTO user_room_access (user_id, room_id) VALUES ($1, $2)", guestID, roomID)
	employeePass := issue(employee, employeeID)
	checkAPI(t, api, route, "", admin, http.StatusConflict)
	checkAPI(t, api, fmt.Sprintf("PATCH /api/admin/rooms/%d", roomID),
		`{"name":"QR test room","capacity":1,"employeeReservedSeats":0}`, admin, http.StatusConflict)

	checkAPI(t, api, cancelRoute(second), "", guest, http.StatusNoContent)
	checkAPI(t, api, cancelRoute(second), "", guest, http.StatusNoContent)
	cancelled, err := store.getQRPass(ctx, second.ID)
	if err != nil || cancelled.RevokedAt == nil || roomFor(visitorID, "guest").GuestAvailable != 1 {
		t.Fatalf("cancelling the pass did not release its seat: %+v, %v", cancelled, err)
	}
	visitorPass := issue(visitor, visitorID)

	cameraRoute := "POST /api/rooms/scan"
	visitorBody := fmt.Sprintf(`{"token":%q}`, tokens[visitorPass.ID])
	checkAPI(t, api, cameraRoute, `{"token":"wrong-qr"}`, nil, http.StatusForbidden)
	execute("DELETE FROM user_room_access WHERE user_id = $1 AND room_id = $2", visitorID, roomID)
	checkAPI(t, api, cameraRoute, visitorBody, nil, http.StatusForbidden)
	execute("INSERT INTO user_room_access (user_id, room_id) VALUES ($1, $2)", visitorID, roomID)
	execute("UPDATE rooms SET capacity = 1 WHERE id = $1", roomID)
	checkAPI(t, api, cameraRoute, visitorBody, nil, http.StatusConflict)
	execute("UPDATE rooms SET capacity = 2 WHERE id = $1", roomID)

	checkAPI(t, api, cameraRoute, visitorBody, nil, http.StatusNoContent)
	checkAPI(t, api, "GET /api/rooms/visit", "", visitor, http.StatusOK)
	checkAPI(t, api, cancelRoute(visitorPass), "", visitor, http.StatusNoContent)
	room := roomFor(guestID, "guest")
	if room.Occupied != 1 || room.Held != 1 || room.Available != 0 || room.GuestAvailable != 0 {
		t.Fatalf("reservation and visit were counted incorrectly: %+v", room)
	}
	checkAPI(t, api, cameraRoute, fmt.Sprintf(`{"token":%q}`, tokens[employeePass.ID]), nil, http.StatusNoContent)
	checkAPI(t, api, route, "", admin, http.StatusConflict)
	checkAPI(t, api, route, "", employee, http.StatusConflict)

	checkAPI(t, api, "POST /api/rooms/exit", "", visitor, http.StatusOK)
	checkAPI(t, api, cameraRoute, visitorBody, nil, http.StatusForbidden)

	checkAPI(t, api, "POST /api/rooms/exit", "", visitor, http.StatusConflict)
	expiredToken, _, err := signer.Sign(roomID, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	checkAPI(t, api, cameraRoute, fmt.Sprintf(`{"token":%q}`, expiredToken), nil, http.StatusConflict)
	checkAPI(t, api, "GET /api/admin/access-events", "", guest, http.StatusForbidden)
	checkAPI(t, api, "GET /api/admin/access-events?before=invalid", "", admin, http.StatusBadRequest)
	response := checkAPI(t, api, "GET /api/admin/access-events", "", admin, http.StatusOK)
	var events []adminAccessEvent
	if err := json.Unmarshal(response.Body.Bytes(), &events); err != nil {
		t.Fatal(err)
	}
	if len(events) < 2 || events[0].Reason == nil || *events[0].Reason != ReasonPassExpired ||
		events[1].Reason == nil || *events[1].Reason != ReasonInvalidPass || events[1].Role == nil || *events[1].Role != "guest" {
		t.Fatalf("unexpected access events: %+v", events)
	}
	for _, event := range events {
		if event.EventType == EventExit && !event.Success {
			t.Fatal("rejected exit should not appear in the access log")
		}
	}
	previousPage := checkAPI(t, api, fmt.Sprintf("GET /api/admin/access-events?before=%d", events[0].ID), "", admin, http.StatusOK)
	var older []adminAccessEvent
	if err := json.Unmarshal(previousPage.Body.Bytes(), &older); err != nil || len(older) != len(events)-1 || older[0].ID != events[1].ID {
		t.Fatalf("unexpected event page: %+v, %v", older, err)
	}

	var otherRoomID int64
	if err := db.QueryRow(ctx, "SELECT id FROM rooms WHERE id <> $1 ORDER BY id LIMIT 1", roomID).Scan(&otherRoomID); err != nil {
		t.Fatal(err)
	}
	logoutPass, err := store.issueQRPass(ctx, adminID, otherRoomID, sessionDigest(admin.Value), signer)
	if err != nil {
		t.Fatal(err)
	}
	checkAPI(t, api, "POST /api/auth/logout", "", admin, http.StatusNoContent)
	logoutClaims, err := qrpass.Verify(signer.PublicKey(), logoutPass.Token, otherRoomID, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	logoutStored, err := store.getQRPass(ctx, logoutClaims.ID)
	if err != nil || logoutStored.RevokedAt == nil {
		t.Fatalf("logout did not revoke the pass: %+v, %v", logoutStored, err)
	}
	if _, err := store.issueQRPass(ctx, adminID, otherRoomID, sessionDigest(admin.Value), signer); !errors.Is(err, errUnauthenticated) {
		t.Fatalf("logged-out session issued a pass: %v", err)
	}

	execute("UPDATE rooms SET active = false WHERE id = $1", roomID)
	checkAPI(t, api, route, "", guest, http.StatusNotFound)
	execute("UPDATE users SET active = false WHERE id = $1", guestID)
	checkAPI(t, api, route, "", guest, http.StatusUnauthorized)
}
