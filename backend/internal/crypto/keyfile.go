package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// EnsureRSAPrivateKeyFile creates a 2048-bit PKCS#8 RSA private key PEM file with 0600 permissions
// if the target path does not already exist.
func EnsureRSAPrivateKeyFile(path string) error {
	path = strings.TrimSpace(path)
	if path == "" {
		return fmt.Errorf("missing OIDC signing private key configuration")
	}
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat OIDC signing private key file: %w", err)
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("generate OIDC signing private key: %w", err)
	}
	encodedKey, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return fmt.Errorf("marshal OIDC signing private key: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("create OIDC signing key directory: %w", err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: encodedKey,
	}), 0600); err != nil {
		return fmt.Errorf("write OIDC signing private key file: %w", err)
	}
	return nil
}
