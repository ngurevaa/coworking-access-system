package qrpass

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestKeyFilePersistsAcrossRestarts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private", "qr.seed")
	if err := CreateKeyFile(path); err != nil {
		t.Fatal(err)
	}
	first, err := LoadSignerFile(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	token, claims, err := first.Sign(5, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := CreateKeyFile(path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected exclusive creation, got %v", err)
	}
	reloaded, err := LoadSignerFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(reloaded.PublicKey(), token, 5, now.Add(time.Second))
	if err != nil || got != claims {
		t.Fatalf("reloaded key did not verify existing pass: %v", err)
	}
}

func TestKeyFileFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qr.seed")
	if err := CreateKeyFile(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, ending := range []string{"\n", "\r\n", "\n\n", "\n\r\n", " ", "extra"} {
		if err := os.WriteFile(path, append(data, ending...), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := LoadSignerFile(path)
		valid := ending == "\n" || ending == "\r\n"
		if valid && err != nil || !valid && !errors.Is(err, ErrInvalidKey) {
			t.Errorf("unexpected result for suffix %q: %v", ending, err)
		}
	}
	if _, err := LoadSignerFile(filepath.Dir(path)); !errors.Is(err, ErrInvalidKey) {
		t.Fatal("expected a directory to be rejected")
	}
}

func TestKeyFilePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows uses directory ACLs")
	}
	path := filepath.Join(t.TempDir(), "private", "qr.seed")
	if err := CreateKeyFile(path); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{path, filepath.Dir(path)} {
		info, err := os.Stat(name)
		if err != nil || info.Mode().Perm()&0077 != 0 {
			t.Fatalf("expected owner-only access to %s", name)
		}
	}
	if err := os.Symlink(path, path+".link"); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSignerFile(path + ".link"); !errors.Is(err, ErrInvalidKey) {
		t.Fatal("accepted symlink")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSignerFile(path); !errors.Is(err, ErrInvalidKey) {
		t.Fatal("accepted publicly readable seed")
	}
}
