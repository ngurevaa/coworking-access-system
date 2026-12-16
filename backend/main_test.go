package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func TestCheckQRKeyWithoutDatabase(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("QR_SIGNING_SEED_FILE", "")
	t.Setenv("QR_SIGNING_SEED", "")

	var seed [ed25519.SeedSize]byte
	rand.Read(seed[:])
	t.Setenv("QR_SIGNING_SEED", base64.StdEncoding.EncodeToString(seed[:]))
	if err := run([]string{"check-qr-key"}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QR_SIGNING_SEED_FILE", filepath.Join(t.TempDir(), "qr.seed"))
	if err := run([]string{"check-qr-key"}); err == nil {
		t.Fatal("accepted conflicting key sources")
	}
	if err := run([]string{"init-qr-key"}); err == nil {
		t.Fatal("generated a new file while a seed was configured")
	}
}

func TestQRKeyStartup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys", "qr.seed")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("QR_SIGNING_SEED", "")
	t.Setenv("QR_SIGNING_SEED_FILE", path)
	for _, args := range [][]string{nil, {"check-qr-key"}} {
		if err := run(args); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected missing key before database setup, got %v", err)
		}
	}
	if err := run([]string{"init-qr-key"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"init-qr-key"}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected refusal to overwrite the key, got %v", err)
	}
	if err := run([]string{"check-qr-key"}); err != nil {
		t.Fatal(err)
	}
	if err := run(nil); err == nil || err.Error() != "DATABASE_URL is required" {
		t.Fatalf("server did not reach database configuration, got %v", err)
	}
	if err := os.WriteFile(path, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run(nil); !errors.Is(err, qrpass.ErrInvalidKey) {
		t.Fatalf("server should reject the damaged key, got %v", err)
	}
	t.Setenv("QR_SIGNING_SEED_FILE", "relative.seed")
	if err := run([]string{"init-qr-key"}); err == nil {
		t.Fatal("allowed a key path relative to the project")
	}
}

func TestDefaultQRKeyLocation(t *testing.T) {
	t.Setenv("QR_SIGNING_SEED", "")
	t.Setenv("QR_SIGNING_SEED_FILE", "")
	root := t.TempDir()
	t.Setenv("AppData", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("HOME", root)
	path, err := qrKeyPath()
	if err != nil {
		t.Fatal(err)
	}
	relative, err := filepath.Rel(root, path)
	if err != nil || !filepath.IsLocal(relative) {
		t.Fatal("key path outside the test user's profile")
	}
	if err := run([]string{"init-qr-key"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"check-qr-key"}); err != nil {
		t.Fatal(err)
	}
}
