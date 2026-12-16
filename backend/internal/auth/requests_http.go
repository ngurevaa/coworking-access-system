package auth

import (
	"errors"
	"net/http"
	"strconv"
)

func (h handler) getRequest(w http.ResponseWriter, r *http.Request, user User) {
	request, err := h.service.store.getEmployeeRequest(r.Context(), user.ID)
	requestResponse(w, http.StatusOK, request, err)
}

func (h handler) submitRequest(w http.ResponseWriter, r *http.Request, user User) {
	request, err := h.service.store.createEmployeeRequest(r.Context(), user.ID)
	requestResponse(w, http.StatusCreated, request, err)
}

func (h handler) listUsers(w http.ResponseWriter, r *http.Request, _ User) {
	users, err := h.service.store.listUsers(r.Context())
	requestResponse(w, http.StatusOK, users, err)
}

func (h handler) listRequests(w http.ResponseWriter, r *http.Request, _ User) {
	requests, err := h.service.store.listEmployeeRequests(r.Context())
	requestResponse(w, http.StatusOK, requests, err)
}

func (h handler) decideRequest(w http.ResponseWriter, r *http.Request, admin User) {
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
	request, err := h.service.decideRequest(r.Context(), admin, id, input.Status)
	requestResponse(w, http.StatusOK, request, err)
}

func requestResponse(w http.ResponseWriter, status int, body any, err error) {
	switch {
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
