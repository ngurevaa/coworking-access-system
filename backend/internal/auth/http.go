package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

const cookieName = "coworking_session"

type handler struct {
	service *Service
	secure  bool
}

func Register(mux *http.ServeMux, service *Service, secure bool) {
	h := handler{service: service, secure: secure}
	var csrf http.CrossOriginProtection
	mux.Handle("POST /api/auth/login", csrf.Handler(http.HandlerFunc(h.login)))
	mux.Handle("POST /api/auth/logout", csrf.Handler(http.HandlerFunc(h.logout)))
	mux.HandleFunc("GET /api/auth/me", h.me)
	mux.Handle("POST /api/auth/register", csrf.Handler(http.HandlerFunc(h.register)))
	mux.HandleFunc("GET /api/employee-request", h.getRequest)
	mux.Handle("POST /api/employee-request", csrf.Handler(http.HandlerFunc(h.submitRequest)))
	mux.HandleFunc("GET /api/admin/users", h.listUsers)
	mux.HandleFunc("GET /api/admin/employee-requests", h.listRequests)
	mux.Handle("PATCH /api/admin/employee-requests/{id}", csrf.Handler(http.HandlerFunc(h.decideRequest)))
	mux.HandleFunc("GET /api/rooms", h.listRooms)
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	user, token, err := h.service.login(r.Context(), input.Email, input.Password, sessionToken(r))
	switch {
	case errors.Is(err, errInvalidCredentials):
		fail(w, http.StatusUnauthorized, "Неверный email или пароль. Проверьте адрес и раскладку клавиатуры")
	case errors.Is(err, errBusy):
		fail(w, http.StatusTooManyRequests, "Сервер занят. Попробуйте войти чуть позже")
	case err != nil:
		serverError(w, err)
	default:
		h.setCookie(w, token, int(sessionTTL.Seconds()))
		respond(w, http.StatusOK, user)
	}
}

func (h handler) me(w http.ResponseWriter, r *http.Request) {
	user, err := h.service.currentUser(r.Context(), sessionToken(r))
	switch {
	case errors.Is(err, errUnauthenticated):
		fail(w, http.StatusUnauthorized, "Требуется вход")
	case err != nil:
		serverError(w, err)
	default:
		respond(w, http.StatusOK, user)
	}
}

func (h handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.logout(r.Context(), sessionToken(r)); err != nil {
		serverError(w, err)
		return
	}
	h.setCookie(w, "", -1)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (h handler) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: value, Path: "/api", MaxAge: maxAge,
		HttpOnly: true, Secure: h.secure, SameSite: http.SameSiteLaxMode,
	})
}

func sessionToken(r *http.Request) string {
	cookie, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func serverError(w http.ResponseWriter, err error) {
	log.Printf("auth: %v", err)
	fail(w, http.StatusInternalServerError, "Ошибка сервера")
}

func readJSON(w http.ResponseWriter, r *http.Request, input any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "Некорректный запрос")
		return false
	}
	return true
}

func (h handler) register(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	err := h.service.register(r.Context(), input.Email, input.Name, input.Password)
	var invalid *accountFieldError
	switch {
	case errors.As(err, &invalid):
		respond(w, http.StatusBadRequest, map[string]string{"error": invalid.message, "field": invalid.field})
	case errors.Is(err, errEmailTaken):
		respond(w, http.StatusConflict, map[string]string{
			"error": "Этот email уже зарегистрирован. Войдите с ним или укажите другой адрес",
			"field": "email",
		})
	case errors.Is(err, errBusy):
		fail(w, http.StatusTooManyRequests, "Попробуйте зарегистрироваться чуть позже")
	case err != nil:
		serverError(w, err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusCreated)
	}
}
