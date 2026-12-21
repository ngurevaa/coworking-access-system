package auth

import (
	"net/http"
	"strconv"
)

func (h handler) listAccessEvents(w http.ResponseWriter, r *http.Request, _ User) {
	var before int64
	if value := r.URL.Query().Get("before"); value != "" {
		var err error
		before, err = strconv.ParseInt(value, 10, 64)
		if err != nil || before <= 0 {
			fail(w, http.StatusBadRequest, "Некорректный идентификатор события")
			return
		}
	}
	events, err := h.service.store.listAccessEvents(r.Context(), before)
	if err != nil {
		serverError(w, err)
		return
	}
	respond(w, http.StatusOK, events)
}
