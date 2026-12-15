package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const sessionTTL = 8 * time.Hour

var (
	errInvalidCredentials = errors.New("invalid credentials")
	errUnauthenticated    = errors.New("unauthenticated")
	errBusy               = errors.New("password processing capacity exceeded")
	errInvalidAccount     = errors.New("provide a valid email, a name and a password of 12 to 72 bytes")
	errEmailTaken         = errors.New("email already registered")
)

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type Service struct {
	store         PostgresStore
	dummyHash     []byte
	passwordSlots chan struct{}
}

func NewService(store PostgresStore) (*Service, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Service{
		store:         store,
		dummyHash:     hash,
		passwordSlots: make(chan struct{}, 4),
	}, nil
}

func (s *Service) CreateEmployee(ctx context.Context, email, name, password string) error {
	return s.createUser(ctx, email, name, password, "employee")
}

func (s *Service) CreateAdmin(ctx context.Context, email, name, password string) error {
	return s.createUser(ctx, email, name, password, "admin")
}

func (s *Service) register(ctx context.Context, email, name, password string) error {
	return s.createUser(ctx, email, name, password, "guest")
}

type accountFieldError struct {
	field   string
	message string
}

func (e *accountFieldError) Error() string { return e.message }

func (s *Service) createUser(ctx context.Context, email, name, password, role string) error {
	email, name = normalizeEmail(email), strings.TrimSpace(name)
	address, err := mail.ParseAddress(email)
	switch {
	case err != nil || address.Address != email || len(email) > 254:
		return &accountFieldError{"email", "Введите адрес электронной почты, например name@example.com"}
	case name == "" || strings.ContainsRune(name, 0):
		return &accountFieldError{"name", "Введите имя"}
	case utf8.RuneCountInString(name) > 100:
		return &accountFieldError{"name", "Сократите имя до 100 символов"}
	case role == "guest" && utf8.RuneCountInString(password) < 12:
		return &accountFieldError{"password", "В пароле должно быть не меньше 12 символов"}
	case len(password) < 12:
		return errInvalidAccount
	case len(password) > 72:
		if role != "guest" {
			return errInvalidAccount
		}
		return &accountFieldError{"password", "Пароль слишком длинный. Сократите его или замените часть символов латинскими буквами или цифрами"}
	}
	select {
	case s.passwordSlots <- struct{}{}:
		defer func() { <-s.passwordSlots }()
	default:
		return errBusy
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.store.createUser(ctx, email, name, string(hash), role)
}

func (s *Service) login(ctx context.Context, email, password, previousToken string) (User, string, error) {
	user, err := s.authenticate(ctx, email, password)
	if err != nil {
		return User{}, "", err
	}

	var random [32]byte
	rand.Read(random[:])
	token := base64.RawURLEncoding.EncodeToString(random[:])

	if err := s.store.replaceSession(ctx, user.ID, sessionDigest(previousToken), sessionDigest(token)); err != nil {
		return User{}, "", err
	}

	return user, token, nil
}

func (s *Service) authenticate(ctx context.Context, email, password string) (User, error) {
	email = normalizeEmail(email)
	if email == "" || len(email) > 254 || len(password) == 0 || len(password) > 72 {
		return User{}, errInvalidCredentials
	}
	select {
	case s.passwordSlots <- struct{}{}:
		defer func() { <-s.passwordSlots }()
	default:
		return User{}, errBusy
	}

	account, err := s.store.credentials(ctx, email)
	if err != nil && !errors.Is(err, errUserNotFound) {
		return User{}, err
	}
	if err != nil {
		// Still compare a hash so an unknown email takes the same password-check path.
		account.passwordHash = s.dummyHash
	}

	if bcrypt.CompareHashAndPassword(account.passwordHash, []byte(password)) != nil || !account.active {
		return User{}, errInvalidCredentials
	}

	return account.user, nil
}

func (s *Service) currentUser(ctx context.Context, token string) (User, error) {
	digest := sessionDigest(token)
	if digest == nil {
		return User{}, errUnauthenticated
	}
	return s.store.sessionUser(ctx, digest)
}

func (s *Service) logout(ctx context.Context, token string) error {
	if digest := sessionDigest(token); digest != nil {
		return s.store.deleteSession(ctx, digest)
	}
	return nil
}

func sessionDigest(token string) []byte {
	if len(token) != base64.RawURLEncoding.EncodedLen(32) {
		return nil
	}
	digest := sha256.Sum256([]byte(token))
	return digest[:]
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
