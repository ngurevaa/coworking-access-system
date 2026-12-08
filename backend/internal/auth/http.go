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
}

func (h handler) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "Некорректный запрос")
		return
	}
	user, token, err := h.service.login(r.Context(), input.Email, input.Password, sessionToken(r))
	switch {
	case errors.Is(err, errInvalidCredentials):
		fail(w, http.StatusUnauthorized, "Неверный email или пароль")
	case errors.Is(err, errBusy):
		fail(w, http.StatusTooManyRequests, "Попробуйте войти чуть позже")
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
