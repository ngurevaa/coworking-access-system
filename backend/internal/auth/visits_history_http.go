
package auth

import (
	"net/http"
)

func (h handler) getVisits(
	w http.ResponseWriter,
	r *http.Request,
	user User,
) {
	filter, ok := parseHistoryFilter(r)
	if !ok {
		fail(w, http.StatusBadRequest, "Некорректные параметры фильтрации")
		return
	}
	visits, err := h.service.store.historyVisits(
		r.Context(),
		user,
		filter,
	)
	if err != nil {
		serverError(w, err)
		return
	}

	respond(w, http.StatusOK, visits)
}

func (h handler) getAccessEvents(
	w http.ResponseWriter,
	r *http.Request,
	user User,
) {
	filter, ok := parseHistoryFilter(r)
	if !ok {
		fail(w, http.StatusBadRequest, "Некорректные параметры фильтрации")
		return
	}
	events, err := h.service.store.historyAccessEvents(
		r.Context(),
		user,
		filter,
	)
	if err != nil {
		serverError(w, err)
		return
	}

	respond(w, http.StatusOK, events)
}
