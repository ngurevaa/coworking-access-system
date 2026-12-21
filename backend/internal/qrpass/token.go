// Package qrpass signs and verifies short-lived coworking QR passes.
// The server must separately track pass ownership and one-time use by ID.
package qrpass

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strings"
	"time"
)

const (
	Lifetime    = 30 * time.Second
	prefix      = "cwp1."
	idSize      = 16
	payloadSize = idSize + 8 + 8
)

var (
	ErrInvalidKey   = errors.New("invalid Ed25519 key")
	ErrInvalidToken = errors.New("invalid QR pass")
	ErrExpired      = errors.New("expired QR pass")
	ErrWrongRoom    = errors.New("QR pass is for another room")

	encoding = base64.RawURLEncoding.Strict()
)

type Claims struct {
	ID       [idSize]byte
	RoomID   int64
	IssuedAt time.Time
}

func (c Claims) ExpiresAt() time.Time { return c.IssuedAt.Add(Lifetime) }

type Signer struct {
	key ed25519.PrivateKey
}

func NewSigner(encodedSeed string) (*Signer, error) {
	if len(encodedSeed) != base64.StdEncoding.EncodedLen(ed25519.SeedSize) {
		return nil, ErrInvalidKey
	}
	seed, err := base64.StdEncoding.Strict().DecodeString(encodedSeed)
	defer clear(seed)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, ErrInvalidKey
	}
	return &Signer{key: ed25519.NewKeyFromSeed(seed)}, nil
}

func (s *Signer) PublicKey() ed25519.PublicKey {
	if s == nil || len(s.key) != ed25519.PrivateKeySize {
		return nil
	}
	return s.key.Public().(ed25519.PublicKey)
}

func (s *Signer) Sign(roomID int64, now time.Time) (string, Claims, error) {
	if s == nil || len(s.key) != ed25519.PrivateKeySize {
		return "", Claims{}, ErrInvalidKey
	}
	if roomID <= 0 || now.UnixMilli() <= 0 {
		return "", Claims{}, ErrInvalidToken
	}
	claims := Claims{RoomID: roomID, IssuedAt: now.UTC().Truncate(time.Millisecond)}
	rand.Read(claims.ID[:])
	var payload [payloadSize]byte
	copy(payload[:], claims.ID[:])
	binary.BigEndian.PutUint64(payload[idSize:], uint64(roomID))
	binary.BigEndian.PutUint64(payload[idSize+8:], uint64(claims.IssuedAt.UnixMilli()))

	message := prefix + encoding.EncodeToString(payload[:])
	signature := ed25519.Sign(s.key, []byte(message))
	return message + "." + encoding.EncodeToString(signature), claims, nil
}

func Verify(key ed25519.PublicKey, token string, roomID int64, now time.Time) (Claims, error) {
	claims, err := VerifyToken(key, token, now)
	if err != nil {
		return Claims{}, err
	}
	if claims.RoomID != roomID {
		return Claims{}, ErrWrongRoom
	}
	return claims, nil
}

// VerifyToken verifies a scanned pass when the room is determined by the token.
func VerifyToken(key ed25519.PublicKey, token string, now time.Time) (Claims, error) {
	if len(key) != ed25519.PublicKeySize {
		return Claims{}, ErrInvalidKey
	}
	separator := len(prefix) + encoding.EncodedLen(payloadSize)
	if len(token) != separator+1+encoding.EncodedLen(ed25519.SignatureSize) ||
		!strings.HasPrefix(token, prefix) || token[separator] != '.' {
		return Claims{}, ErrInvalidToken
	}
	signature, err := encoding.DecodeString(token[separator+1:])
	if err != nil || !ed25519.Verify(key, []byte(token[:separator]), signature) {
		return Claims{}, ErrInvalidToken
	}
	payload, err := encoding.DecodeString(token[len(prefix):separator])
	if err != nil || len(payload) != payloadSize {
		return Claims{}, ErrInvalidToken
	}
	var claims Claims
	copy(claims.ID[:], payload[:idSize])
	claims.RoomID = int64(binary.BigEndian.Uint64(payload[idSize:]))
	issued := int64(binary.BigEndian.Uint64(payload[idSize+8:]))
	claims.IssuedAt = time.UnixMilli(issued).UTC()
	switch {
	case claims.RoomID <= 0 || issued <= 0 || now.Before(claims.IssuedAt):
		return Claims{}, ErrInvalidToken
	case !now.Before(claims.ExpiresAt()):
		return Claims{}, ErrExpired
	}
	return claims, nil
}
