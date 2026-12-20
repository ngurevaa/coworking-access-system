package auth

import (
	"errors"
	"net/http"
	"strconv"
)

func (h handler) enterRoom(
	w http.ResponseWriter,
	r *http.Request,
	user User,
) {
	roomID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || roomID <= 0 {
		fail(w, http.StatusBadRequest, "Некорректный ID помещения")
		return
	}

	visit, err := h.service.enterRoom(r.Context(), user, roomID)
	if err != nil {
		writeVisitError(w, err)
		return
	}

	respond(w, http.StatusCreated, visit)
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
