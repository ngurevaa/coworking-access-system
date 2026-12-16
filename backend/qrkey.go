package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/ngurevaa/coworking-access-system/backend/internal/qrpass"
)

func qrKeyPath() (string, error) {
	if path := os.Getenv("QR_SIGNING_SEED_FILE"); path != "" {
		if !filepath.IsAbs(path) {
			return "", errors.New("QR_SIGNING_SEED_FILE must be an absolute path")
		}
		return path, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "coworking-access-system", "qr-signing.seed"), nil
}

func initQRKey() error {
	if os.Getenv("QR_SIGNING_SEED") != "" {
		return errors.New("unset QR_SIGNING_SEED before creating a signing key file")
	}
	path, err := qrKeyPath()
	if err != nil {
		return err
	}
	if err := qrpass.CreateKeyFile(path); err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("signing key already exists, use check-qr-key: %w", err)
		}
		return fmt.Errorf("create QR signing key: %w", err)
	}
	log.Printf("Created QR signing key at %s", path)
	return nil
}

func loadQRSigner() (*qrpass.Signer, error) {
	if seed := os.Getenv("QR_SIGNING_SEED"); seed != "" {
		if os.Getenv("QR_SIGNING_SEED_FILE") != "" {
			return nil, errors.New("set only one of QR_SIGNING_SEED_FILE and QR_SIGNING_SEED")
		}
		return qrpass.NewSigner(seed)
	}
	path, err := qrKeyPath()
	if err != nil {
		return nil, err
	}
	signer, err := qrpass.LoadSignerFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("missing QR signing key, provision it or run init-qr-key for a new installation: %w", err)
	}
	return signer, err
}
