package auth

import (
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"time"
)

func (h handler) issueQRPass(w http.ResponseWriter, r *http.Request, user User) {
	roomID, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	if err != nil || roomID <= 0 {
		fail(w, http.StatusBadRequest, "Некорректный идентификатор помещения")
		return
	}

	pass, err := h.service.store.issueQRPass(r.Context(), user.ID, roomID, sessionDigest(sessionToken(r)), h.qrSigner)
	switch {
	case errors.Is(err, errUnauthenticated):
		fail(w, http.StatusUnauthorized, "Требуется вход")
	case errors.Is(err, errRoomNotFound):
		fail(w, http.StatusNotFound, "Помещение не найдено")
	case errors.Is(err, errEntryWindowRequired):
		fail(w, http.StatusForbidden, "Сейчас нет действующего допуска. Обратитесь к администратору")
	case errors.Is(err, errRoomAccessDenied):
		fail(w, http.StatusForbidden, "У вас нет доступа в это помещение")
	case errors.Is(err, errAlreadyInside):
		fail(w, http.StatusConflict, "Сначала необходимо завершить текущее посещение")
	case errors.Is(err, errRoomFull):
		fail(w, http.StatusConflict, "В помещении сейчас нет свободных мест. Выберите другое помещение")
	case errors.Is(err, errGuestSeatsFull):
		fail(w, http.StatusConflict, "Свободные места зарезервированы для сотрудников. Выберите другое помещение")
	case err != nil:
		serverError(w, err)
	default:
		respond(w, http.StatusCreated, pass)
	}
}

func (h handler) cancelQRPass(w http.ResponseWriter, r *http.Request, user User) {
	roomID, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	var id [16]byte
	encodedID := r.PathValue("passId")
	if err != nil || roomID <= 0 || len(encodedID) != hex.EncodedLen(len(id)) {
		fail(w, http.StatusBadRequest, "Некорректный идентификатор пропуска")
		return
	}
	if _, err := hex.Decode(id[:], []byte(encodedID)); err != nil {
		fail(w, http.StatusBadRequest, "Некорректный идентификатор пропуска")
		return
	}

	err = h.service.store.revokeQRPass(r.Context(), user.ID, roomID, id, time.Now())
	if err != nil && !errors.Is(err, errQRPassUnavailable) {
		serverError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}
