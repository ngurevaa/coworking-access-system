package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func (h handler) scanPass(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Token string `json:"token"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if h.qrSigner == nil {
		fail(w, http.StatusServiceUnavailable, "Проверка QR недоступна")
		return
	}
	claims, err := qrpass.VerifyToken(h.qrSigner.PublicKey(), input.Token, time.Now())
	if err != nil {
		rejection := errQRPassUnavailable
		if errors.Is(err, qrpass.ErrExpired) {
			rejection = errQRPassExpired
		}
		if err := h.service.store.recordRejectedScan(r.Context(), claims.ID, claims.RoomID, accessReason(rejection)); err != nil {
			serverError(w, err)
			return
		}
		writeVisitError(w, rejection)
		return
	}
	if err := h.service.enterWithPass(r.Context(), claims); err != nil {
		writeVisitError(w, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h handler) activeVisit(w http.ResponseWriter, r *http.Request, user User) {
	visit, err := h.service.store.activeVisit(r.Context(), user.ID)
	if err != nil {
		serverError(w, err)
		return
	}
	respond(w, http.StatusOK, visit)
}

func (h handler) exitRoom(
	w http.ResponseWriter,
	r *http.Request,
	user User,
) {
	visit, err := h.service.exitRoom(r.Context(), user)
	if err != nil {
		writeVisitError(w, err)
		return
	}

	respond(w, http.StatusOK, visit)
}

func writeVisitError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errQRPassExpired):
		fail(w, http.StatusConflict, "Срок действия QR-пропуска истёк")
	case errors.Is(err, errQRPassUnavailable):
		fail(w, http.StatusForbidden, "QR-пропуск недействителен или уже использован")
	case errors.Is(err, errRoomNotFound):
		fail(w, http.StatusNotFound, "Помещение не найдено")
	case errors.Is(err, errRoomInactive):
		fail(w, http.StatusForbidden, "Помещение неактивно")
	case errors.Is(err, errUserInactive):
		fail(w, http.StatusForbidden, "Пользователь неактивен")
	case errors.Is(err, errAccessDenied):
		fail(w, http.StatusForbidden, "Нет доступа в это помещение")
	case errors.Is(err, errRoomFull):
		fail(w, http.StatusConflict, "В помещении нет свободных мест")
	case errors.Is(err, errGuestSeatsFull):
		fail(w, http.StatusConflict, "Все места для гостей заняты")
	case errors.Is(err, errAlreadyInside):
		fail(w, http.StatusConflict, "У вас уже есть активное посещение")
	case errors.Is(err, errNoActiveVisit):
		fail(w, http.StatusConflict, "У вас нет активного посещения")
	default:
		serverError(w, err)
	}
}
