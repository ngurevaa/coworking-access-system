package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func TestCheckQRKeyWithoutDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("QR_SIGNING_SEED", "")
	if err := run([]string{"check-qr-key"}); !errors.Is(err, qrpass.ErrInvalidKey) {
		t.Fatalf("expected a missing key error, got %v", err)
	}

	var seed [ed25519.SeedSize]byte
	rand.Read(seed[:])
	t.Setenv("QR_SIGNING_SEED", base64.StdEncoding.EncodeToString(seed[:]))
	if err := run([]string{"check-qr-key"}); err != nil {
		t.Fatal(err)
	}
}
