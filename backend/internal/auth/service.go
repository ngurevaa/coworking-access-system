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

	"golang.org/x/crypto/bcrypt"
)

const sessionTTL = 8 * time.Hour

var (
	errInvalidCredentials = errors.New("invalid credentials")
	errUnauthenticated    = errors.New("unauthenticated")
	errBusy               = errors.New("login capacity exceeded")
)

type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

type Service struct {
	store      PostgresStore
	dummyHash  []byte
	loginSlots chan struct{}
}

func NewService(store PostgresStore) (*Service, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(rand.Text()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Service{
		store:      store,
		dummyHash:  hash,
		loginSlots: make(chan struct{}, 4),
	}, nil
}

func (s *Service) CreateEmployee(ctx context.Context, email, name, password string) error {
	email, name = normalizeEmail(email), strings.TrimSpace(name)
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 || name == "" || len(password) < 12 || len(password) > 72 {
		return errors.New("provide a valid email, a name and a password of 12 to 72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.store.createEmployee(ctx, email, name, string(hash))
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
	case s.loginSlots <- struct{}{}:
		defer func() { <-s.loginSlots }()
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
