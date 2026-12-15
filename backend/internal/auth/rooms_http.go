package auth

import (
	"errors"
	"net/http"
)

func (h handler) listRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.service.listRooms(r.Context(), sessionToken(r))
	switch {
	case errors.Is(err, errUnauthenticated):
		fail(w, http.StatusUnauthorized, "Требуется вход")
	case err != nil:
		serverError(w, err)
	default:
		respond(w, http.StatusOK, rooms)
	}
}
