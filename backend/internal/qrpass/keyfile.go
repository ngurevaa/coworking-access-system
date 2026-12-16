package qrpass

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// CreateKeyFile generates a new signing seed. Existing keys are never replaced.
func CreateKeyFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	var seed [ed25519.SeedSize]byte
	rand.Read(seed[:])
	defer clear(seed[:])
	data := base64.StdEncoding.AppendEncode(nil, seed[:])
	defer clear(data)

	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return errors.Join(err, os.Remove(path))
	}
	return nil
}

func LoadSignerFile(path string) (*Signer, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: expected a regular file", ErrInvalidKey)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !os.SameFile(info, opened) {
		return nil, fmt.Errorf("%w: key file changed while opening", ErrInvalidKey)
	}
	// Windows uses the ACL inherited from the private configuration directory.
	if runtime.GOOS != "windows" && opened.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("%w: restrict key file permissions to 0600 or 0400", ErrInvalidKey)
	}
	// Allow one trailing LF or CRLF from a secret provisioning tool.
	size := base64.StdEncoding.EncodedLen(ed25519.SeedSize)
	data, err := io.ReadAll(io.LimitReader(file, int64(size+3)))
	if err != nil {
		return nil, err
	}
	defer clear(data)
	if len(data) > 0 && data[len(data)-1] == '\n' {
		data = bytes.TrimSuffix(data[:len(data)-1], []byte("\r"))
	}
	return NewSigner(string(data))
}
