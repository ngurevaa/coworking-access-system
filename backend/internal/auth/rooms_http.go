package auth

import "net/http"

func (h handler) listRooms(w http.ResponseWriter, r *http.Request, user User) {
	rooms, err := h.service.store.listRooms(r.Context(), user)
	if err != nil {
		serverError(w, err)
		return
	}
	respond(w, http.StatusOK, rooms)
}
