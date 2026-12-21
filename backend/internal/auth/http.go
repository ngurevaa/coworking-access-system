package auth

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

const cookieName = "coworking_session"

type handler struct {
	service  *Service
	secure   bool
	qrSigner *qrpass.Signer
}

func Register(mux *http.ServeMux, service *Service, secure bool, signer *qrpass.Signer) {
	h := handler{service: service, secure: secure, qrSigner: signer}
	api := http.NewServeMux()
	var csrf http.CrossOriginProtection
	mux.Handle("/api/", csrf.Handler(api))

	api.HandleFunc("POST /api/auth/login", h.login)
	api.HandleFunc("POST /api/auth/register", h.register)

	const anyRole = ""
	private := func(pattern, role string, next func(http.ResponseWriter, *http.Request, User)) {
		api.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			user, err := service.currentUser(r.Context(), sessionToken(r))
			switch {
			case errors.Is(err, errUnauthenticated):
				fail(w, http.StatusUnauthorized, "Требуется вход")
			case err != nil:
				serverError(w, err)
			case role != anyRole && role != user.Role:
				fail(w, http.StatusForbidden, "Недостаточно прав")
			default:
				next(w, r, user)
			}
		})
	}
	private("POST /api/auth/logout", anyRole, h.logout)
	private("GET /api/auth/me", anyRole, h.me)
	private("GET /api/rooms", anyRole, h.listRooms)
	private("POST /api/rooms/{roomId}/passes", anyRole, h.issueQRPass)
	private("DELETE /api/rooms/{roomId}/passes/{passId}", anyRole, h.cancelQRPass)
	private("GET /api/employee-request", anyRole, h.getRequest)
	private("POST /api/employee-request", "guest", h.submitRequest)
	private("GET /api/admin/access-events", "admin", h.listAccessEvents)
	private("GET /api/admin/users", "admin", h.listUsers)
	private("GET /api/admin/employee-requests", "admin", h.listRequests)
	private("PATCH /api/admin/employee-requests/{id}", "admin", h.decideRequest)
	private("POST /api/admin/rooms", "admin", h.createRoom)
	private("PATCH /api/admin/rooms/{roomId}", "admin", h.updateRoom)
	api.HandleFunc("POST /api/rooms/scan", h.scanPass)
	private("GET /api/rooms/visit", anyRole, h.activeVisit)
	private("POST /api/rooms/exit", anyRole, h.exitRoom)
	private("GET /api/visits", anyRole, h.getVisits)
	private("GET /api/access-events", anyRole, h.getAccessEvents)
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

func (h handler) me(w http.ResponseWriter, _ *http.Request, user User) {
	respond(w, http.StatusOK, user)
}

func (h handler) logout(w http.ResponseWriter, r *http.Request, _ User) {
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
