package qrpass

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSignAndVerify(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := NewSigner(base64.StdEncoding.EncodeToString(private.Seed()))
	if err != nil || !public.Equal(signer.PublicKey()) {
		t.Fatal("could not restore the signing key")
	}
	now := time.UnixMilli(1700000000123).UTC()
	token, pass, err := signer.Sign(42, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 135 || !strings.HasPrefix(token, "cwp1.") {
		t.Fatal("unexpected v1 token format")
	}
	if pass.RoomID != 42 || pass.IssuedAt != now || pass.ExpiresAt() != now.Add(30*time.Second) {
		t.Fatal("incorrect room or validity interval")
	}
	for _, at := range []time.Time{now, pass.ExpiresAt().Add(-time.Nanosecond)} {
		got, err := Verify(public, token, 42, at)
		if err != nil || got != pass {
			t.Fatalf("valid pass rejected at %v: %v", at, err)
		}
	}
	second, other, err := signer.Sign(42, now)
	if err != nil || second == token || other.ID == pass.ID {
		t.Fatal("passes issued in the same millisecond must have distinct IDs")
	}
}


const (
	testPublicKey = "0kdo8LatnjRa91gqi0jXb_fzIYeHKiqgOYVeIiXJb5g"
	testToken     = "cwp1.AAECAwQFBgcICQoLDA0ODwAAAAAAAAAqAAABi8_laHs." +
		"Jt40yq8AzQknQlGTrrJpy9_VVkrM1RUn4D36dN_olGD3X5ar2b8MspUtzLgO-YlFeI3WzOd4lI04pQBEjcYYBw"
)

func TestVerifyV1(t *testing.T) {
	public, err := base64.RawURLEncoding.DecodeString(testPublicKey)
	if err != nil {
		t.Fatal(err)
	}
	now := time.UnixMilli(1700000000123).UTC()
	want := Claims{ID: [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, RoomID: 42, IssuedAt: now}
	if got, err := Verify(public, testToken, 42, now); err != nil || got != want {
		t.Fatalf("incompatible with v1 fixture: %v", err)
	}
	otherKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		key   ed25519.PublicKey
		token string
		room  int64
		at    time.Time
		want  error
	}{
		{"wrong key", otherKey, testToken, 42, now, ErrInvalidToken},
		{"missing key", nil, testToken, 42, now, ErrInvalidKey},
		{"short key", public[:31], testToken, 42, now, ErrInvalidKey},
		{"wrong room", public, testToken, 41, now, ErrWrongRoom},
		{"future", public, testToken, 42, now.Add(-time.Nanosecond), ErrInvalidToken},
		{"expiry boundary", public, testToken, 42, now.Add(30 * time.Second), ErrExpired},
		{"expired", public, testToken, 42, now.Add(time.Minute), ErrExpired},
		{"empty", public, "", 42, now, ErrInvalidToken},
		{"truncated", public, testToken[:100], 42, now, ErrInvalidToken},
		{"extra segment", public, testToken + ".x", 42, now, ErrInvalidToken},
		{"unknown version", public, "cwp2" + testToken[4:], 42, now, ErrInvalidToken},
		{"modified payload", public, strings.Replace(testToken, "AAEC", "BAEC", 1), 42, now, ErrInvalidToken},
		{"modified signature", public, strings.Replace(testToken, ".Jt", ".Kt", 1), 42, now, ErrInvalidToken},
		{"noncanonical base64", public, testToken[:134] + "x", 42, now, ErrInvalidToken},
		{"newline", public, testToken[:134] + "\n", 42, now, ErrInvalidToken},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Verify(tc.key, tc.token, tc.room, tc.at)
			if !errors.Is(err, tc.want) || got != (Claims{}) {
				t.Fatalf("expected no claims and %v, got %v and %v", tc.want, got, err)
			}
		})
	}
}

func TestInvalidSigningInputs(t *testing.T) {
	for _, seed := range []string{"", strings.Repeat("!", 44), strings.Repeat("A", 44), testPublicKey} {
		if _, err := NewSigner(seed); !errors.Is(err, ErrInvalidKey) {
			t.Fatal("accepted invalid seed")
		}
	}
	var empty Signer
	if empty.PublicKey() != nil {
		t.Fatal("uninitialized signer returned a public key")
	}
	if _, _, err := empty.Sign(42, time.Now()); !errors.Is(err, ErrInvalidKey) {
		t.Fatal("accepted uninitialized signer")
	}
	var seed [ed25519.SeedSize]byte
	rand.Read(seed[:])
	signer, err := NewSigner(base64.StdEncoding.EncodeToString(seed[:]))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := signer.Sign(0, time.Now()); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("accepted invalid room")
	}
	if _, _, err := signer.Sign(42, time.Time{}); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("accepted missing issue time")
	}
}

func TestVerifyRejectsMalformedSignedPayload(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	
	message := "cwp1." + strings.Repeat("!", 43)
	signature := ed25519.Sign(private, []byte(message))
	token := message + "." + base64.RawURLEncoding.EncodeToString(signature)
	if _, err := Verify(public, token, 42, time.Now()); !errors.Is(err, ErrInvalidToken) {
		t.Fatal("accepted malformed signed payload")
	}
}
