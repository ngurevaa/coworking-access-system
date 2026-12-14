package auth

import (
	"errors"
	"net/http"
	"strconv"
)

func (h handler) getRequest(w http.ResponseWriter, r *http.Request) {
	request, err := h.service.getRequest(r.Context(), sessionToken(r))
	requestResponse(w, http.StatusOK, request, err)
}

func (h handler) submitRequest(w http.ResponseWriter, r *http.Request) {
	request, err := h.service.submitRequest(r.Context(), sessionToken(r))
	requestResponse(w, http.StatusCreated, request, err)
}

func (h handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.listUsers(r.Context(), sessionToken(r))
	requestResponse(w, http.StatusOK, users, err)
}

func (h handler) listRequests(w http.ResponseWriter, r *http.Request) {
	requests, err := h.service.listRequests(r.Context(), sessionToken(r))
	requestResponse(w, http.StatusOK, requests, err)
}

func (h handler) decideRequest(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Status string `json:"status"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	id, parseErr := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if parseErr != nil {
		id = 0
	}
	request, err := h.service.decideRequest(r.Context(), sessionToken(r), id, input.Status)
	requestResponse(w, http.StatusOK, request, err)
}

func requestResponse(w http.ResponseWriter, status int, body any, err error) {
	switch {
	case errors.Is(err, errUnauthenticated):
		fail(w, http.StatusUnauthorized, "Требуется вход")
	case errors.Is(err, errForbidden):
		fail(w, http.StatusForbidden, "Недостаточно прав")
	case errors.Is(err, errInvalidDecision):
		fail(w, http.StatusBadRequest, "Некорректное решение по заявке")
	case errors.Is(err, errRequestConflict):
		fail(w, http.StatusConflict, "Статус заявки уже изменился. Обновите страницу")
	case errors.Is(err, errRequestNotFound):
		fail(w, http.StatusNotFound, "Заявка не найдена")
	case err != nil:
		serverError(w, err)
	default:
		respond(w, status, body)
	}
}
