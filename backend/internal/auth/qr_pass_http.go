package auth

import (
	"errors"
	"net/http"
	"strconv"
)

func (h handler) issueQRPass(w http.ResponseWriter, r *http.Request, user User) {
	roomID, err := strconv.ParseInt(r.PathValue("roomId"), 10, 64)
	if err != nil || roomID <= 0 {
		fail(w, http.StatusBadRequest, "Некорректный идентификатор помещения")
		return
	}

	pass, err := h.service.store.issueQRPass(r.Context(), user.ID, roomID, h.qrSigner)
	switch {
	case errors.Is(err, errUnauthenticated):
		fail(w, http.StatusUnauthorized, "Требуется вход")
	case errors.Is(err, errRoomNotFound):
		fail(w, http.StatusNotFound, "Помещение не найдено")
	case errors.Is(err, errRoomAccessDenied):
		fail(w, http.StatusForbidden, "У вас нет доступа в это помещение")
	case errors.Is(err, errAlreadyInside):
		fail(w, http.StatusConflict, "Сначала необходимо завершить текущее посещение")
	case errors.Is(err, errRoomFull):
		fail(w, http.StatusConflict, "В помещении нет свободных мест")
	case errors.Is(err, errGuestSeatsFull):
		fail(w, http.StatusConflict, "Свободные места зарезервированы для сотрудников")
	case err != nil:
		serverError(w, err)
	default:
		respond(w, http.StatusCreated, pass)
	}
}
